// TEST: checks comments, notifications and audit log

package server

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
)

func dataOf(body map[string]any) []any {
	items, _ := body["data"].([]any)
	return items
}

func totalOf(body map[string]any) int {
	n, _ := body["total"].(float64)
	return int(n)
}

func (w *world) unread(t *testing.T, token string) int {
	t.Helper()
	code, body := w.call(t, token, http.MethodGet, "/notifications/unread-count", nil)
	expect(t, "unread count", code, http.StatusOK)
	n, _ := body["unread"].(float64)
	return int(n)
}

// firstID returns the id of the first row of a list endpoint.
func (w *world) firstID(t *testing.T, token, path string) int {
	t.Helper()
	code, body := w.call(t, token, http.MethodGet, path, nil)
	expect(t, "list "+path, code, http.StatusOK)
	items := dataOf(body)
	if len(items) == 0 {
		t.Fatalf("%s returned no rows", path)
	}
	return int(items[0].(map[string]any)["id"].(float64))
}

// ---------- COMMENTS + NOTIFICATIONS ----------

func TestComments_CreateListAndNotify(t *testing.T) {
	w := newWorld(t)
	_, taskID, pmToken := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)

	// The member was added to the project and assigned a task: 2 unread. The PM did both
	// actions himself, so he gets nothing.
	if got := w.unread(t, mToken); got != 2 {
		t.Errorf("member unread = %d, want 2", got)
	}
	if got := w.unread(t, pmToken); got != 0 {
		t.Errorf("pm unread = %d, want 0", got)
	}

	url := fmt.Sprintf("/tasks/%d/comments", taskID)
	code, body := w.call(t, mToken, http.MethodPost, url, map[string]any{"body": "Started working on it"})
	expect(t, "member comments", code, http.StatusCreated)
	if body["author_name"] != "a-member" {
		t.Errorf("author_name = %v, want a-member", body["author_name"])
	}

	code, body = w.call(t, pmToken, http.MethodGet, url, nil)
	expect(t, "pm lists comments", code, http.StatusOK)
	if totalOf(body) != 1 {
		t.Errorf("comments total = %d, want 1", totalOf(body))
	}

	// The PM (manager and creator, counted once) is told. The author is never told about his own comment.
	if got := w.unread(t, pmToken); got != 1 {
		t.Errorf("pm unread after comment = %d, want 1", got)
	}
	if got := w.unread(t, mToken); got != 2 {
		t.Errorf("member unread after own comment = %d, want 2", got)
	}

	code, _ = w.call(t, mToken, http.MethodPost, url, map[string]any{"body": "   "})
	expect(t, "blank comment", code, http.StatusBadRequest)
	code, _ = w.call(t, mToken, http.MethodPost, url, map[string]any{})
	expect(t, "missing body", code, http.StatusBadRequest)
}

func TestComments_VisibilityIsolationAndDelete(t *testing.T) {
	w := newWorld(t)
	_, taskID, pmToken := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)
	url := fmt.Sprintf("/tasks/%d/comments", taskID)

	code, body := w.call(t, mToken, http.MethodPost, url, map[string]any{"body": "first"})
	expect(t, "member comments", code, http.StatusCreated)
	commentID := idOf(t, body)

	// A colleague who cannot see the task cannot read or write its comments.
	oToken := w.login(t, w.aOtherMember)
	code, _ = w.call(t, oToken, http.MethodGet, url, nil)
	expect(t, "unassigned member reads comments", code, http.StatusNotFound)
	code, _ = w.call(t, oToken, http.MethodPost, url, map[string]any{"body": "hi"})
	expect(t, "unassigned member comments", code, http.StatusNotFound)

	// Another tenant gets 404 for everything.
	bToken := w.login(t, w.bAdmin)
	code, _ = w.call(t, bToken, http.MethodGet, url, nil)
	expect(t, "tenant B reads comments", code, http.StatusNotFound)
	code, _ = w.call(t, bToken, http.MethodPost, url, map[string]any{"body": "hi"})
	expect(t, "tenant B comments", code, http.StatusNotFound)
	commentURL := fmt.Sprintf("/comments/%d", commentID)
	code, _ = w.call(t, bToken, http.MethodDelete, commentURL, nil)
	expect(t, "tenant B deletes comment", code, http.StatusNotFound)

	// A PM who is not the author (and not Org Admin) cannot delete it; the author and the Org Admin can.
	code, _ = w.call(t, pmToken, http.MethodDelete, commentURL, nil)
	expect(t, "pm deletes member comment", code, http.StatusForbidden)
	code, _ = w.call(t, mToken, http.MethodDelete, commentURL, nil)
	expect(t, "author deletes comment", code, http.StatusNoContent)
	code, _ = w.call(t, mToken, http.MethodDelete, commentURL, nil)
	expect(t, "delete twice", code, http.StatusNotFound)

	code, body = w.call(t, mToken, http.MethodPost, url, map[string]any{"body": "second"})
	expect(t, "member comments again", code, http.StatusCreated)
	adminToken := w.login(t, w.aAdmin)
	code, _ = w.call(t, adminToken, http.MethodDelete, fmt.Sprintf("/comments/%d", idOf(t, body)), nil)
	expect(t, "org admin deletes comment", code, http.StatusNoContent)
}

func TestNotifications_OnlyOwnAndMarkRead(t *testing.T) {
	w := newWorld(t)
	w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)
	oToken := w.login(t, w.aOtherMember)
	bToken := w.login(t, w.bAdmin)

	noteID := w.firstID(t, mToken, "/notifications")
	readURL := fmt.Sprintf("/notifications/%d/read", noteID)

	// Somebody else's notification looks like it does not exist.
	code, _ := w.call(t, oToken, http.MethodPatch, readURL, nil)
	expect(t, "colleague marks my notification", code, http.StatusNotFound)
	code, _ = w.call(t, bToken, http.MethodPatch, readURL, nil)
	expect(t, "tenant B marks my notification", code, http.StatusNotFound)
	if got := w.unread(t, mToken); got != 2 {
		t.Errorf("unread after foreign attempts = %d, want 2", got)
	}

	code, _ = w.call(t, mToken, http.MethodPatch, readURL, nil)
	expect(t, "owner marks read", code, http.StatusNoContent)
	if got := w.unread(t, mToken); got != 1 {
		t.Errorf("unread after one read = %d, want 1", got)
	}

	code, body := w.call(t, mToken, http.MethodPost, "/notifications/read-all", nil)
	expect(t, "read all", code, http.StatusOK)
	if n, _ := body["updated"].(float64); n != 1 {
		t.Errorf("read-all updated = %v, want 1", body["updated"])
	}
	if got := w.unread(t, mToken); got != 0 {
		t.Errorf("unread after read-all = %d, want 0", got)
	}

	// filter: only unread
	code, body = w.call(t, mToken, http.MethodGet, "/notifications?unread=true", nil)
	expect(t, "list unread", code, http.StatusOK)
	if totalOf(body) != 0 {
		t.Errorf("unread list total = %d, want 0", totalOf(body))
	}
	// the other tenant sees none of it
	code, body = w.call(t, bToken, http.MethodGet, "/notifications", nil)
	expect(t, "tenant B notifications", code, http.StatusOK)
	if totalOf(body) != 0 {
		t.Errorf("tenant B notifications = %d, want 0", totalOf(body))
	}
}

func TestNotifications_StatusChangeTellsManager(t *testing.T) {
	w := newWorld(t)
	_, taskID, pmToken := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)

	code, _ := w.call(t, mToken, http.MethodPatch, fmt.Sprintf("/tasks/%d", taskID), map[string]any{"status": "done"})
	expect(t, "assignee finishes task", code, http.StatusOK)
	if got := w.unread(t, pmToken); got != 1 {
		t.Errorf("pm unread after status change = %d, want 1", got)
	}
}

// ---------- AUDIT LOG ----------

func TestAuditLog_RecordsAndIsAdminOnly(t *testing.T) {
	w := newWorld(t)
	_, taskID, pmToken := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)
	adminToken := w.login(t, w.aAdmin)

	code, _ := w.call(t, mToken, http.MethodPatch, fmt.Sprintf("/tasks/%d", taskID), map[string]any{"status": "in_progress"})
	expect(t, "status change", code, http.StatusOK)

	code, body := w.call(t, adminToken, http.MethodGet, "/audit-logs?page_size=100", nil)
	expect(t, "admin reads audit log", code, http.StatusOK)
	actions := map[string]bool{}
	for _, item := range dataOf(body) {
		actions[item.(map[string]any)["action"].(string)] = true
	}
	for _, want := range []string{"project.created", "project.member_added", "task.created", "task.updated"} {
		if !actions[want] {
			t.Errorf("audit log has no %q entry (got %v)", want, actions)
		}
	}

	// filter by entity: only the task rows, and the update remembers the status change
	code, body = w.call(t, adminToken, http.MethodGet, fmt.Sprintf("/audit-logs?entity_type=task&entity_id=%d", taskID), nil)
	expect(t, "filter audit log", code, http.StatusOK)
	if totalOf(body) != 2 { // task.created + task.updated
		t.Errorf("task audit rows = %d, want 2", totalOf(body))
	}
	foundStatus := false
	for _, item := range dataOf(body) {
		row := item.(map[string]any)
		if row["action"] == "task.updated" {
			details, _ := row["details"].(map[string]any)
			foundStatus = details["status_to"] == "in_progress"
		}
	}
	if !foundStatus {
		t.Error("task.updated entry should record status_to = in_progress")
	}

	// only Org Admins may read it
	code, _ = w.call(t, pmToken, http.MethodGet, "/audit-logs", nil)
	expect(t, "pm reads audit log", code, http.StatusForbidden)
	code, _ = w.call(t, mToken, http.MethodGet, "/audit-logs", nil)
	expect(t, "member reads audit log", code, http.StatusForbidden)
	code, _ = w.call(t, "", http.MethodGet, "/audit-logs", nil)
	expect(t, "no token", code, http.StatusUnauthorized)

	// tenant B sees nothing of tenant A's history
	bToken := w.login(t, w.bAdmin)
	code, body = w.call(t, bToken, http.MethodGet, "/audit-logs", nil)
	expect(t, "tenant B audit log", code, http.StatusOK)
	if totalOf(body) != 0 {
		t.Errorf("tenant B audit rows = %d, want 0", totalOf(body))
	}
}

func TestAuditLog_PlatformActivityIsSeparate(t *testing.T) {
	w := newWorld(t)
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	root := w.client.User.Create().
		SetName("root").
		SetEmail("root@test.local").
		SetPasswordHash(hash).
		SetRole(entuser.RoleSuperAdmin).
		SaveX(context.Background())
	rootToken := w.login(t, root)

	code, body := w.call(t, rootToken, http.MethodPost, "/admin/tenants", map[string]any{
		"name":               "Tenant C",
		"code":               "tenant-c",
		"contact_email":      "c@test.local",
		"org_admin_name":     "C Admin",
		"org_admin_email":    "c-admin@test.local",
		"org_admin_password": "Passw0rd!org",
	})
	expect(t, "create tenant", code, http.StatusCreated)
	tenantID := idOf(t, body)

	code, _ = w.call(t, rootToken, http.MethodPatch, fmt.Sprintf("/admin/tenants/%d/status", tenantID), map[string]any{"active": false})
	expect(t, "deactivate tenant", code, http.StatusOK)

	code, body = w.call(t, rootToken, http.MethodGet, "/admin/activity", nil)
	expect(t, "platform activity", code, http.StatusOK)
	actions := map[string]bool{}
	for _, item := range dataOf(body) {
		actions[item.(map[string]any)["action"].(string)] = true
	}
	if !actions["tenant.created"] || !actions["tenant.deactivated"] {
		t.Errorf("platform activity missing tenant events: %v", actions)
	}

	// Platform events are never part of a tenant's own audit log...
	aToken := w.login(t, w.aAdmin)
	code, body = w.call(t, aToken, http.MethodGet, "/audit-logs", nil)
	expect(t, "tenant audit log", code, http.StatusOK)
	for _, item := range dataOf(body) {
		if action := item.(map[string]any)["action"].(string); action == "tenant.created" {
			t.Error("tenant audit log must not contain platform events")
		}
	}
	// ...and tenant users cannot open the platform feed.
	code, _ = w.call(t, aToken, http.MethodGet, "/admin/activity", nil)
	expect(t, "tenant admin opens platform activity", code, http.StatusForbidden)
}
