// TEST: checks password rules

package server

import (
	"context"
	"fmt"
	"testing"
	"time"

	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
)

func TestPasswordReset(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	super := w.client.User.Create().SetName("root").SetEmail("root@test.local").
		SetPasswordHash("x").SetRole(entuser.RoleSuperAdmin).SaveX(ctx)
	token := func(id int, role entuser.Role, tenant *int) string {
		tk, err := auth.NewToken("test-secret-for-isolation-tests", id, role, tenant, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		return tk
	}
	admin := token(w.aAdmin.ID, w.aAdmin.Role, w.aAdmin.TenantID)
	other := token(w.bAdmin.ID, w.bAdmin.Role, w.bAdmin.TenantID)
	member := token(w.aMember.ID, w.aMember.Role, w.aMember.TenantID)
	root := token(super.ID, super.Role, nil)
	user := func(id int) string { return fmt.Sprintf("/users/%d/password", id) }
	org := fmt.Sprintf("/admin/tenants/%d/admin-password", *w.aAdmin.TenantID)
	const next = "N3w!Passw0rd"

	cases := []struct {
		name, token, path, email, password string
		want                               int
	}{
		{"cross tenant", other, user(w.aMember.ID), "", next, 404},
		{"member forbidden", member, user(w.aPM.ID), "", next, 403},
		{"org admin target", admin, user(w.aAdmin.ID), "", next, 404},
		{"weak password", admin, user(w.aMember.ID), "", "password", 400},
		{"own member", admin, user(w.aMember.ID), "", next, 204},
		{"org admin on admin route", admin, org, w.aAdmin.Email, next, 403},
		{"admin of another tenant", root, org, w.bAdmin.Email, next, 404},
		{"super admin", root, org, w.aAdmin.Email, next, 204},
	}
	for _, c := range cases {
		body := map[string]any{"password": c.password, "email": c.email}
		if got, _ := w.call(t, c.token, "POST", c.path, body); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
	saved := w.client.User.GetX(ctx, w.aMember.ID).PasswordHash
	if auth.CheckPassword(next, saved) != nil {
		t.Error("new password was not saved")
	}
}
