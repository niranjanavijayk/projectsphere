package server

import (
	"context"
	"net/http"
	"testing"

	"projectsphere/ent"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
)

func newSuperAdmin(t *testing.T, w *world) *ent.User {
	t.Helper()
	hash, err := auth.HashPassword(testPassword)
	if err != nil {
		t.Fatal(err)
	}
	return w.client.User.Create().SetName("super").SetEmail("super@test.local").
		SetPasswordHash(hash).SetRole(entuser.RoleSuperAdmin).SaveX(context.Background())
}

func TestPlatformSettings(t *testing.T) {
	w := newWorld(t)
	super := w.login(t, newSuperAdmin(t, w))
	orgAdmin := w.login(t, w.aAdmin)
	newOrg := map[string]any{"name": "Gamma", "code": "gamma", "contact_email": "g@test.local",
		"org_admin_name": "Gamma Admin", "org_admin_email": "gamma-admin@test.local", "org_admin_password": testPassword}

	code, _ := w.call(t, orgAdmin, http.MethodGet, "/admin/settings", nil)
	expect(t, "org admin reads settings", code, http.StatusForbidden)

	code, body := w.call(t, super, http.MethodGet, "/admin/settings", nil)
	expect(t, "default settings", code, http.StatusOK)
	if body["allow_new_organizations"] != true {
		t.Errorf("registration should be open by default: %v", body)
	}

	code, _ = w.call(t, super, http.MethodPut, "/admin/settings", map[string]any{"support_email": "bad", "allow_new_organizations": false})
	expect(t, "invalid email", code, http.StatusBadRequest)

	code, _ = w.call(t, super, http.MethodPut, "/admin/settings", map[string]any{"support_email": "help@test.local", "allow_new_organizations": false})
	expect(t, "turn registration off", code, http.StatusOK)
	code, _ = w.call(t, super, http.MethodPost, "/admin/tenants", newOrg)
	expect(t, "create while off", code, http.StatusForbidden)

	code, _ = w.call(t, super, http.MethodPut, "/admin/settings", map[string]any{"support_email": "", "allow_new_organizations": true})
	expect(t, "turn registration on", code, http.StatusOK)
	code, _ = w.call(t, super, http.MethodPost, "/admin/tenants", newOrg)
	expect(t, "create while on", code, http.StatusCreated)
}
