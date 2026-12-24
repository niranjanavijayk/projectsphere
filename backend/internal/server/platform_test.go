// TEST: checks platform settings and support access

package server

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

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

func TestSupportAccessGrant(t *testing.T) {
	w := newWorld(t)
	super := w.login(t, newSuperAdmin(t, w))
	tenantID := *w.aAdmin.TenantID
	tenantBID := *w.bAdmin.TenantID
	statusPath := fmt.Sprintf("/admin/tenants/%d/support-access", tenantID)
	viewPath := fmt.Sprintf("/admin/tenants/%d/support-view", tenantID)

	code, _ := w.call(t, super, http.MethodGet, viewPath, nil)
	expect(t, "support view requires a grant", code, http.StatusForbidden)

	code, _ = w.call(t, w.login(t, w.aPM), http.MethodPost, "/organization/support-access", map[string]any{
		"expires_in_minutes": 30,
		"reason":             "project manager cannot grant support",
	})
	expect(t, "only organization admins can grant", code, http.StatusForbidden)

	code, _ = w.call(t, w.login(t, w.aAdmin), http.MethodPost, "/organization/support-access", map[string]any{
		"expires_in_minutes": 30,
		"reason":             "help diagnose the project dashboard",
	})
	expect(t, "organization grants support access", code, http.StatusOK)

	code, _ = w.call(t, super, http.MethodGet, statusPath, nil)
	expect(t, "super admin sees grant status", code, http.StatusOK)

	code, _ = w.call(t, super, http.MethodGet, viewPath, nil)
	expect(t, "super admin can view granted tenant summary", code, http.StatusOK)

	code, _ = w.call(t, w.login(t, w.aAdmin), http.MethodPost, "/organization/support-access/revoke", nil)
	expect(t, "organization revokes support access", code, http.StatusOK)

	code, _ = w.call(t, super, http.MethodGet, viewPath, nil)
	expect(t, "revoked grant blocks support view", code, http.StatusForbidden)

	code, _ = w.call(t, w.login(t, w.aAdmin), http.MethodPost, "/organization/support-access", map[string]any{
		"expires_in_minutes": 1441,
		"reason":             "invalid duration",
	})
	expect(t, "duration has an upper limit", code, http.StatusBadRequest)

	_, err := w.client.SupportAccessGrant.Create().
		SetTenantID(tenantBID).
		SetGrantedByID(w.bAdmin.ID).
		SetReason("expired support").
		SetExpiresAt(time.Now().UTC().Add(-time.Minute)).
		Save(context.Background())
	if err != nil {
		t.Fatalf("create expired support grant: %v", err)
	}
	expiredViewPath := fmt.Sprintf("/admin/tenants/%d/support-view", tenantBID)
	code, _ = w.call(t, super, http.MethodGet, expiredViewPath, nil)
	expect(t, "expired grant blocks support view", code, http.StatusForbidden)
}
