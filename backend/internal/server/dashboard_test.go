// TEST: checks dashboard numbers

package server

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
)

// num reads a number from nested JSON, e.g. num(body, "tasks", "by_status", "todo").
// A missing key gives -1, so "absent" and "zero" can be told apart.
func num(body map[string]any, keys ...string) int {
	var cur any = body
	for _, k := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			return -1
		}
		cur, ok = m[k]
		if !ok {
			return -1
		}
	}
	f, ok := cur.(float64)
	if !ok {
		return -1
	}
	return int(f)
}

func TestDashboard_TenantNumbersAndRoles(t *testing.T) {
	w := newWorld(t)
	projectID, _, pmToken := w.createProjectWithTask(t)
	adminToken := w.login(t, w.aAdmin)
	mToken := w.login(t, w.aMember)

	// a second task, already overdue, assigned to nobody
	code, _ := w.call(t, pmToken, http.MethodPost, fmt.Sprintf("/projects/%d/tasks", projectID),
		map[string]any{"title": "Late report", "due_date": "2020-01-01T00:00:00Z"})
	expect(t, "create overdue task", code, http.StatusCreated)

	// Org Admin: the whole tenant
	code, body := w.call(t, adminToken, http.MethodGet, "/dashboard", nil)
	expect(t, "admin dashboard", code, http.StatusOK)
	checks := []struct {
		label string
		got   int
		want  int
	}{
		{"projects total", num(body, "projects", "total"), 1},
		{"projects planning", num(body, "projects", "by_status", "planning"), 1},
		{"tasks total", num(body, "tasks", "total"), 2},
		{"tasks todo", num(body, "tasks", "by_status", "todo"), 2},
		{"tasks done", num(body, "tasks", "by_status", "done"), 0},
		{"tasks overdue", num(body, "tasks", "overdue"), 1},
		{"total users", num(body, "total_users"), 4}, // admin, pm, member, other member
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("admin %s = %d, want %d", c.label, c.got, c.want)
		}
	}
	if list, _ := body["overdue_tasks"].([]any); len(list) != 1 {
		t.Errorf("overdue_tasks has %d rows, want 1", len(list))
	}
	if list, _ := body["recent_activity"].([]any); len(list) == 0 {
		t.Error("admin should see recent_activity")
	}

	// Team Member: only the own task, no user count, no activity feed
	code, body = w.call(t, mToken, http.MethodGet, "/dashboard", nil)
	expect(t, "member dashboard", code, http.StatusOK)
	if got := num(body, "tasks", "total"); got != 1 {
		t.Errorf("member tasks total = %d, want 1", got)
	}
	if got := num(body, "my_open_tasks"); got != 1 {
		t.Errorf("member my_open_tasks = %d, want 1", got)
	}
	if got := num(body, "total_users"); got != -1 {
		t.Errorf("member must not see total_users (got %d)", got)
	}
	if _, present := body["recent_activity"]; present {
		t.Error("member must not see recent_activity")
	}

	// finishing the task lowers my_open_tasks
	code, _ = w.call(t, mToken, http.MethodGet, "/my/tasks", nil)
	expect(t, "my tasks", code, http.StatusOK)
	taskID := w.firstID(t, mToken, "/my/tasks")
	code, _ = w.call(t, mToken, http.MethodPatch, fmt.Sprintf("/tasks/%d", taskID), map[string]any{"status": "done"})
	expect(t, "member finishes task", code, http.StatusOK)
	code, body = w.call(t, mToken, http.MethodGet, "/dashboard", nil)
	expect(t, "member dashboard again", code, http.StatusOK)
	if got := num(body, "my_open_tasks"); got != 0 {
		t.Errorf("my_open_tasks after done = %d, want 0", got)
	}

	// a colleague without any work sees zeros
	oToken := w.login(t, w.aOtherMember)
	code, body = w.call(t, oToken, http.MethodGet, "/dashboard", nil)
	expect(t, "other member dashboard", code, http.StatusOK)
	if got := num(body, "tasks", "total"); got != 0 {
		t.Errorf("other member tasks total = %d, want 0", got)
	}
}

func TestDashboard_NeverMixesTenants(t *testing.T) {
	w := newWorld(t)
	w.createProjectWithTask(t)
	bToken := w.login(t, w.bAdmin)

	code, body := w.call(t, bToken, http.MethodGet, "/dashboard", nil)
	expect(t, "tenant B dashboard", code, http.StatusOK)
	if num(body, "projects", "total") != 0 || num(body, "tasks", "total") != 0 {
		t.Errorf("tenant B must see no data of tenant A: %v", body)
	}
	if got := num(body, "total_users"); got != 1 { // only b-admin
		t.Errorf("tenant B total_users = %d, want 1", got)
	}
	if list, _ := body["recent_activity"].([]any); len(list) != 0 {
		t.Errorf("tenant B recent_activity has %d rows, want 0", len(list))
	}
}

func TestDashboard_PlatformIsSeparate(t *testing.T) {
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

	code, body := w.call(t, rootToken, http.MethodGet, "/admin/dashboard", nil)
	expect(t, "platform dashboard", code, http.StatusOK)
	if num(body, "total_tenants") != 2 || num(body, "active_tenants") != 2 || num(body, "inactive_tenants") != 0 {
		t.Errorf("unexpected tenant numbers: %v", body)
	}

	code, _ = w.call(t, rootToken, http.MethodPatch, fmt.Sprintf("/admin/tenants/%d/status", *w.aAdmin.TenantID), map[string]any{"active": false})
	expect(t, "deactivate tenant", code, http.StatusOK)
	code, body = w.call(t, rootToken, http.MethodGet, "/admin/dashboard", nil)
	expect(t, "platform dashboard again", code, http.StatusOK)
	if num(body, "active_tenants") != 1 || num(body, "inactive_tenants") != 1 {
		t.Errorf("after deactivation: %v", body)
	}
	if _, leaked := body["projects"]; leaked {
		t.Error("platform dashboard must not contain tenant business data")
	}

	// tenant users cannot open it; the Super Admin has no tenant dashboard
	bToken := w.login(t, w.bAdmin)
	code, _ = w.call(t, bToken, http.MethodGet, "/admin/dashboard", nil)
	expect(t, "tenant admin opens platform dashboard", code, http.StatusForbidden)
	code, _ = w.call(t, rootToken, http.MethodGet, "/dashboard", nil)
	expect(t, "super admin opens tenant dashboard", code, http.StatusForbidden)
}
