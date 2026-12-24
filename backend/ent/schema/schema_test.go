// TEST: checks database schema

package schema

import (
	"testing"

	"entgo.io/ent"
)

// hasField reports whether a schema (including its mixins) defines a field.
func hasField(s ent.Interface, name string) bool {
	for _, f := range s.Fields() {
		if f.Descriptor().Name == name {
			return true
		}
	}
	for _, m := range s.Mixin() {
		for _, f := range m.Fields() {
			if f.Descriptor().Name == name {
				return true
			}
		}
	}
	return false
}

// SECURITY GUARD: every table that holds a tenant's business data must have
// tenant_id. If someone adds a new tenant table and forgets it, this fails.
func TestTenantOwnedSchemasHaveTenantID(t *testing.T) {
	tenantOwned := map[string]ent.Interface{
		"Project":       Project{},
		"ProjectMember": ProjectMember{},
		"Task":          Task{},
		"Comment":       Comment{},
		"Attachment":    Attachment{},
		"Notification":  Notification{},
	}
	for name, s := range tenantOwned {
		if !hasField(s, "tenant_id") {
			t.Errorf("%s must have a tenant_id field", name)
		}
	}
}

func TestUserPasswordHashIsSensitive(t *testing.T) {
	for _, f := range (User{}).Fields() {
		if f.Descriptor().Name == "password_hash" && !f.Descriptor().Sensitive {
			t.Error("password_hash must be marked Sensitive so it is never printed or serialized")
		}
	}
}

func TestUserTenantIsOptionalForSuperAdmin(t *testing.T) {
	for _, f := range (User{}).Fields() {
		if f.Descriptor().Name == "tenant_id" && !f.Descriptor().Optional {
			t.Error("user.tenant_id must be optional (super admins have no tenant)")
		}
	}
}
