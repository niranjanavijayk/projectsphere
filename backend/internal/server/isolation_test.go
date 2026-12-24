// TEST: checks tenant isolation and roles

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"projectsphere/ent"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
	"projectsphere/internal/testutil"
)

const testPassword = "Passw0rd!test"

type world struct {
	router *gin.Engine
	client *ent.Client
	// tenant A
	aAdmin, aPM, aMember, aOtherMember *ent.User
	// tenant B
	bAdmin *ent.User
}

func newUser(t *testing.T, c *ent.Client, tenantID int, name string, role entuser.Role) *ent.User {
	t.Helper()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	return c.User.Create().
		SetTenantID(tenantID).
		SetName(name).
		SetEmail(name + "@test.local").
		SetPasswordHash(hash).
		SetRole(role).
		SaveX(context.Background())
}

func newWorld(t *testing.T) *world {
	t.Helper()
	gin.SetMode(gin.TestMode)
	client := testutil.NewClient(t)
	ctx := context.Background()

	tenantA := client.Tenant.Create().SetName("Tenant A").SetCode("tenant-a").SetContactEmail("a@test.local").SaveX(ctx)
	tenantB := client.Tenant.Create().SetName("Tenant B").SetCode("tenant-b").SetContactEmail("b@test.local").SaveX(ctx)

	w := &world{client: client}
	w.aAdmin = newUser(t, client, tenantA.ID, "a-admin", entuser.RoleOrgAdmin)
	w.aPM = newUser(t, client, tenantA.ID, "a-pm", entuser.RoleProjectManager)
	w.aMember = newUser(t, client, tenantA.ID, "a-member", entuser.RoleTeamMember)
	w.aOtherMember = newUser(t, client, tenantA.ID, "a-other", entuser.RoleTeamMember)
	w.bAdmin = newUser(t, client, tenantB.ID, "b-admin", entuser.RoleOrgAdmin)

	w.router = NewRouter(Deps{
		Logger:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		DB:        okPinger{},
		Client:    client,
		JWTSecret: "test-secret-for-isolation-tests",
	})
	return w
}

// call sends one JSON request and returns the status code and the decoded JSON body.
func (w *world) call(t *testing.T, token, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)

	var decoded map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &decoded)
	return rec.Code, decoded
}

func (w *world) login(t *testing.T, u *ent.User) string {
	t.Helper()
	code, body := w.call(t, "", http.MethodPost, "/auth/login", map[string]string{"email": u.Email, "password": testPassword})
	if code != http.StatusOK {
		t.Fatalf("login %s: status %d body %v", u.Email, code, body)
	}
	return body["token"].(string)
}

func idOf(t *testing.T, body map[string]any) int {
	t.Helper()
	v, ok := body["id"].(float64)
	if !ok {
		t.Fatalf("no id in response: %v", body)
	}
	return int(v)
}

func expect(t *testing.T, label string, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("%s: status = %d, want %d", label, got, want)
	}
}

// createProjectWithTask: the PM of tenant A makes a project, adds a member, creates a task for them.
func (w *world) createProjectWithTask(t *testing.T) (projectID, taskID int, pmToken string) {
	t.Helper()
	pmToken = w.login(t, w.aPM)
	code, body := w.call(t, pmToken, http.MethodPost, "/projects", map[string]any{"name": "Website redesign"})
	expect(t, "create project", code, http.StatusCreated)
	projectID = idOf(t, body)

	code, _ = w.call(t, pmToken, http.MethodPost, fmt.Sprintf("/projects/%d/members", projectID), map[string]any{"user_id": w.aMember.ID})
	expect(t, "add member", code, http.StatusNoContent)

	code, body = w.call(t, pmToken, http.MethodPost, fmt.Sprintf("/projects/%d/tasks", projectID),
		map[string]any{"title": "Draw wireframes", "assignee_id": w.aMember.ID, "priority": "high"})
	expect(t, "create task", code, http.StatusCreated)
	taskID = idOf(t, body)
	return projectID, taskID, pmToken
}

// ---------- TENANT ISOLATION ----------

func TestProjectName_UniqueWithinTenantOnly(t *testing.T) {
	w := newWorld(t)
	aToken, bToken := w.login(t, w.aAdmin), w.login(t, w.bAdmin)

	code, _ := w.call(t, aToken, http.MethodPost, "/projects", map[string]any{"name": "Apollo"})
	expect(t, "first project", code, http.StatusCreated)
	code, _ = w.call(t, aToken, http.MethodPost, "/projects", map[string]any{"name": " apollo "})
	expect(t, "same name, same tenant", code, http.StatusConflict)
	code, _ = w.call(t, bToken, http.MethodPost, "/projects", map[string]any{"name": "Apollo"})
	expect(t, "same name, other tenant", code, http.StatusCreated)

	code, body := w.call(t, aToken, http.MethodPost, "/projects", map[string]any{"name": "Zeus"})
	expect(t, "second project", code, http.StatusCreated)
	url := fmt.Sprintf("/projects/%d", idOf(t, body))
	code, _ = w.call(t, aToken, http.MethodPatch, url, map[string]any{"name": "APOLLO"})
	expect(t, "rename onto existing name", code, http.StatusConflict)
	code, _ = w.call(t, aToken, http.MethodPatch, url, map[string]any{"name": "zeus"})
	expect(t, "change only the letter case", code, http.StatusOK)
}

func TestTenantIsolation_OtherTenantGets404(t *testing.T) {
	w := newWorld(t)
	projectID, taskID, _ := w.createProjectWithTask(t)
	bToken := w.login(t, w.bAdmin)

	projectURL := fmt.Sprintf("/projects/%d", projectID)
	taskURL := fmt.Sprintf("/tasks/%d", taskID)

	cases := []struct {
		label, method, path string
		body                any
	}{
		{"get project", http.MethodGet, projectURL, nil},
		{"update project", http.MethodPatch, projectURL, map[string]any{"name": "hacked"}},
		{"delete project", http.MethodDelete, projectURL, nil},
		{"list project members", http.MethodGet, projectURL + "/members", nil},
		{"add member to project", http.MethodPost, projectURL + "/members", map[string]any{"user_id": w.bAdmin.ID}},
		{"list project tasks", http.MethodGet, projectURL + "/tasks", nil},
		{"create task in project", http.MethodPost, projectURL + "/tasks", map[string]any{"title": "x"}},
		{"get task", http.MethodGet, taskURL, nil},
		{"update task", http.MethodPatch, taskURL, map[string]any{"status": "done"}},
		{"delete task", http.MethodDelete, taskURL, nil},
		{"get user of other tenant", http.MethodGet, fmt.Sprintf("/users/%d", w.aMember.ID), nil},
		{"update user of other tenant", http.MethodPatch, fmt.Sprintf("/users/%d", w.aMember.ID), map[string]any{"is_active": false}},
	}
	for _, tc := range cases {
		code, _ := w.call(t, bToken, tc.method, tc.path, tc.body)
		expect(t, "tenant B "+tc.label, code, http.StatusNotFound)
	}

	// Lists must simply be empty for tenant B, never contain A's rows.
	for _, path := range []string{"/projects", "/tasks"} {
		code, body := w.call(t, bToken, http.MethodGet, path, nil)
		expect(t, "tenant B list "+path, code, http.StatusOK)
		if total, _ := body["total"].(float64); total != 0 {
			t.Errorf("tenant B %s total = %v, want 0", path, total)
		}
	}
	code, body := w.call(t, bToken, http.MethodGet, "/users", nil)
	expect(t, "tenant B list users", code, http.StatusOK)
	if total, _ := body["total"].(float64); total != 1 { // only b-admin
		t.Errorf("tenant B users total = %v, want 1", total)
	}

	// The project must be untouched.
	aToken := w.login(t, w.aAdmin)
	code, body = w.call(t, aToken, http.MethodGet, projectURL, nil)
	expect(t, "tenant A still sees project", code, http.StatusOK)
	if body["name"] != "Website redesign" {
		t.Errorf("project name changed to %v", body["name"])
	}
}

func TestTenantIsolation_CannotUseOtherTenantsUsers(t *testing.T) {
	w := newWorld(t)
	bToken := w.login(t, w.bAdmin)

	// B creates a project with its own admin as manager...
	code, body := w.call(t, bToken, http.MethodPost, "/projects", map[string]any{"name": "B project"})
	expect(t, "B create project", code, http.StatusCreated)
	bProject := idOf(t, body)

	// ...but cannot put tenant A's user into it, nor make an A user the manager.
	code, _ = w.call(t, bToken, http.MethodPost, fmt.Sprintf("/projects/%d/members", bProject), map[string]any{"user_id": w.aMember.ID})
	expect(t, "add A user to B project", code, http.StatusBadRequest)
	code, _ = w.call(t, bToken, http.MethodPost, "/projects", map[string]any{"name": "x", "manager_id": w.aPM.ID})
	expect(t, "A user as B manager", code, http.StatusBadRequest)
}

func TestTenantID_IsIgnoredIfClientSendsIt(t *testing.T) {
	w := newWorld(t)
	aToken := w.login(t, w.aAdmin)
	// Extra "tenant_id" in the body must have no effect: the project still belongs to tenant A.
	code, body := w.call(t, aToken, http.MethodPost, "/projects", map[string]any{"name": "sneaky", "tenant_id": 999})
	expect(t, "create with tenant_id", code, http.StatusCreated)
	id := idOf(t, body)
	p := w.client.Project.GetX(context.Background(), id)
	if p.TenantID != *w.aAdmin.TenantID {
		t.Errorf("project tenant = %d, want %d", p.TenantID, *w.aAdmin.TenantID)
	}
}

// ---------- ROLES (RBAC) ----------

func TestRBAC_TeamMemberCannotManage(t *testing.T) {
	w := newWorld(t)
	projectID, taskID, _ := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)

	code, _ := w.call(t, mToken, http.MethodPost, "/projects", map[string]any{"name": "nope"})
	expect(t, "member create project", code, http.StatusForbidden)
	code, _ = w.call(t, mToken, http.MethodGet, "/users", nil)
	expect(t, "member list users", code, http.StatusForbidden)
	code, _ = w.call(t, mToken, http.MethodPost, "/users", map[string]any{"name": "x", "email": "x@test.local", "password": "Passw0rd!x", "role": "team_member"})
	expect(t, "member create user", code, http.StatusForbidden)
	code, _ = w.call(t, mToken, http.MethodGet, "/admin/tenants", nil)
	expect(t, "member opens admin api", code, http.StatusForbidden)

	// members can see their project, but not change it
	code, _ = w.call(t, mToken, http.MethodGet, fmt.Sprintf("/projects/%d", projectID), nil)
	expect(t, "member sees own project", code, http.StatusOK)
	code, _ = w.call(t, mToken, http.MethodPatch, fmt.Sprintf("/projects/%d", projectID), map[string]any{"name": "mine now"})
	expect(t, "member edits project", code, http.StatusForbidden)
	code, _ = w.call(t, mToken, http.MethodPost, fmt.Sprintf("/projects/%d/tasks", projectID), map[string]any{"title": "x"})
	expect(t, "member creates task", code, http.StatusForbidden)
	code, _ = w.call(t, mToken, http.MethodDelete, fmt.Sprintf("/tasks/%d", taskID), nil)
	expect(t, "member deletes task", code, http.StatusForbidden)
}

func TestRBAC_AssigneeMayOnlyChangeStatus(t *testing.T) {
	w := newWorld(t)
	_, taskID, _ := w.createProjectWithTask(t)
	mToken := w.login(t, w.aMember)
	url := fmt.Sprintf("/tasks/%d", taskID)

	code, body := w.call(t, mToken, http.MethodPatch, url, map[string]any{"status": "in_progress"})
	expect(t, "assignee changes status", code, http.StatusOK)
	if body["status"] != "in_progress" {
		t.Errorf("status = %v, want in_progress", body["status"])
	}
	code, _ = w.call(t, mToken, http.MethodPatch, url, map[string]any{"title": "renamed"})
	expect(t, "assignee changes title", code, http.StatusForbidden)
	code, _ = w.call(t, mToken, http.MethodPatch, url, map[string]any{"priority": "low", "status": "done"})
	expect(t, "assignee changes priority", code, http.StatusForbidden)

	// a member of the same tenant who is NOT assigned cannot even see the task
	oToken := w.login(t, w.aOtherMember)
	code, _ = w.call(t, oToken, http.MethodGet, url, nil)
	expect(t, "unassigned member reads task", code, http.StatusNotFound)
	code, _ = w.call(t, oToken, http.MethodPatch, url, map[string]any{"status": "done"})
	expect(t, "unassigned member updates task", code, http.StatusNotFound)
}

func TestRBAC_OnlyOrgAdminManagesUsers(t *testing.T) {
	w := newWorld(t)
	adminToken := w.login(t, w.aAdmin)
	pmToken := w.login(t, w.aPM)

	code, body := w.call(t, adminToken, http.MethodPost, "/users",
		map[string]any{"name": "New Hire", "email": "new.hire@test.local", "password": "Passw0rd!new", "role": "team_member"})
	expect(t, "admin creates user", code, http.StatusCreated)
	newID := idOf(t, body)
	if _, leaked := body["password_hash"]; leaked {
		t.Error("response must never contain password_hash")
	}

	code, _ = w.call(t, adminToken, http.MethodPost, "/users",
		map[string]any{"name": "Dup", "email": "new.hire@test.local", "password": "Passw0rd!new", "role": "team_member"})
	expect(t, "duplicate email", code, http.StatusConflict)
	code, _ = w.call(t, adminToken, http.MethodPost, "/users",
		map[string]any{"name": "Root", "email": "root@test.local", "password": "Passw0rd!new", "role": "super_admin"})
	expect(t, "create super_admin", code, http.StatusBadRequest)

	code, _ = w.call(t, pmToken, http.MethodGet, "/users", nil)
	expect(t, "pm can list users", code, http.StatusOK)
	code, _ = w.call(t, pmToken, http.MethodPatch, fmt.Sprintf("/users/%d", newID), map[string]any{"is_active": false})
	expect(t, "pm cannot update user", code, http.StatusForbidden)

	code, _ = w.call(t, adminToken, http.MethodPatch, fmt.Sprintf("/users/%d", w.aAdmin.ID), map[string]any{"is_active": false})
	expect(t, "admin cannot deactivate self", code, http.StatusBadRequest)
}

func TestRBAC_OtherProjectManagerCannotTouchProject(t *testing.T) {
	w := newWorld(t)
	projectID, _, _ := w.createProjectWithTask(t)
	otherPM := newUser(t, w.client, *w.aPM.TenantID, "a-pm2", entuser.RoleProjectManager)
	token := w.login(t, otherPM)

	// not manager and not member -> project is invisible
	code, _ := w.call(t, token, http.MethodGet, fmt.Sprintf("/projects/%d", projectID), nil)
	expect(t, "other PM reads project", code, http.StatusNotFound)
	code, _ = w.call(t, token, http.MethodDelete, fmt.Sprintf("/projects/%d", projectID), nil)
	expect(t, "other PM deletes project", code, http.StatusNotFound)

	// the Org Admin can manage it
	adminToken := w.login(t, w.aAdmin)
	code, _ = w.call(t, adminToken, http.MethodPatch, fmt.Sprintf("/projects/%d", projectID), map[string]any{"status": "active"})
	expect(t, "admin updates project", code, http.StatusOK)
}

func TestNoToken_Returns401(t *testing.T) {
	w := newWorld(t)
	for _, path := range []string{"/projects", "/tasks", "/users", "/my/tasks"} {
		code, _ := w.call(t, "", http.MethodGet, path, nil)
		expect(t, "no token "+path, code, http.StatusUnauthorized)
	}
}

// ---------- LISTS: pagination, search, filter, sort ----------

func TestTaskList_PaginationSearchFilterSort(t *testing.T) {
	w := newWorld(t)
	projectID, _, pmToken := w.createProjectWithTask(t) // 1 task already ("Draw wireframes", high)
	tasksURL := fmt.Sprintf("/projects/%d/tasks", projectID)

	titles := []string{"Write copy", "Fix login bug", "Design logo", "Review budget"}
	for _, title := range titles {
		code, _ := w.call(t, pmToken, http.MethodPost, tasksURL, map[string]any{"title": title, "priority": "low"})
		expect(t, "create "+title, code, http.StatusCreated)
	}

	// 5 tasks in total; page 2 with page_size 2 holds 2 of them
	code, body := w.call(t, pmToken, http.MethodGet, tasksURL+"?page=2&page_size=2", nil)
	expect(t, "page 2", code, http.StatusOK)
	if body["total"].(float64) != 5 || len(body["data"].([]any)) != 2 || body["page"].(float64) != 2 {
		t.Errorf("unexpected page: %v", body)
	}
	// last page has the remainder
	_, body = w.call(t, pmToken, http.MethodGet, tasksURL+"?page=3&page_size=2", nil)
	if len(body["data"].([]any)) != 1 {
		t.Errorf("page 3 should have 1 item, got %v", body["data"])
	}

	// search (case-insensitive)
	_, body = w.call(t, pmToken, http.MethodGet, tasksURL+"?q=LOGIN", nil)
	if body["total"].(float64) != 1 {
		t.Errorf("search LOGIN total = %v, want 1", body["total"])
	}
	// filter by priority
	_, body = w.call(t, pmToken, http.MethodGet, tasksURL+"?priority=high", nil)
	if body["total"].(float64) != 1 {
		t.Errorf("priority=high total = %v, want 1", body["total"])
	}
	// sort by title ascending
	_, body = w.call(t, pmToken, http.MethodGet, tasksURL+"?sort=title&order=asc", nil)
	first := body["data"].([]any)[0].(map[string]any)["title"]
	if first != "Design logo" {
		t.Errorf("first title = %v, want Design logo", first)
	}
	// unknown sort field falls back safely instead of failing or injecting SQL
	code, _ = w.call(t, pmToken, http.MethodGet, tasksURL+"?sort=title;drop%20table%20tasks", nil)
	expect(t, "weird sort", code, http.StatusOK)
	// invalid enum filter
	code, _ = w.call(t, pmToken, http.MethodGet, tasksURL+"?status=banana", nil)
	expect(t, "bad status filter", code, http.StatusBadRequest)
}

func TestMyTasks_OnlyShowsMyAssignedTasks(t *testing.T) {
	w := newWorld(t)
	w.createProjectWithTask(t) // assigned to aMember

	code, body := w.call(t, w.login(t, w.aMember), http.MethodGet, "/my/tasks", nil)
	expect(t, "my tasks", code, http.StatusOK)
	if body["total"].(float64) != 1 {
		t.Errorf("member my tasks total = %v, want 1", body["total"])
	}
	_, body = w.call(t, w.login(t, w.aOtherMember), http.MethodGet, "/my/tasks", nil)
	if body["total"].(float64) != 0 {
		t.Errorf("other member my tasks total = %v, want 0", body["total"])
	}
}

func TestTaskValidation(t *testing.T) {
	w := newWorld(t)
	projectID, _, pmToken := w.createProjectWithTask(t)
	tasksURL := fmt.Sprintf("/projects/%d/tasks", projectID)

	code, _ := w.call(t, pmToken, http.MethodPost, tasksURL, map[string]any{"title": ""})
	expect(t, "empty title", code, http.StatusBadRequest)
	code, _ = w.call(t, pmToken, http.MethodPost, tasksURL, map[string]any{"title": "x", "priority": "urgent"})
	expect(t, "bad priority", code, http.StatusBadRequest)
	// aOtherMember is in the tenant but NOT a member of the project
	code, _ = w.call(t, pmToken, http.MethodPost, tasksURL, map[string]any{"title": "x", "assignee_id": w.aOtherMember.ID})
	expect(t, "assignee not in project", code, http.StatusBadRequest)
	code, _ = w.call(t, pmToken, http.MethodGet, "/tasks/abc", nil)
	expect(t, "bad id", code, http.StatusBadRequest)
}
