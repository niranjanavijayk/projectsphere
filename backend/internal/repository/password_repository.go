package repository

import (
	"context"

	entuser "projectsphere/ent/user"
)

// SetPasswordInTenant updates the hash only if the user is in this tenant AND has an allowed role.
// It returns the number of rows changed (0 = no such user for this caller).
func (r *UserRepository) SetPasswordInTenant(ctx context.Context, tenantID, id int, hash string, roles ...entuser.Role) (int, error) {
	return r.client.User.Update().
		Where(entuser.ID(id), entuser.TenantID(tenantID), entuser.RoleIn(roles...)).
		SetPasswordHash(hash).
		Save(ctx)
}

func (r *UserRepository) OrgAdminID(ctx context.Context, tenantID int, email string) (int, error) {
	return r.client.User.Query().
		Where(entuser.TenantID(tenantID), entuser.EmailEqualFold(email), entuser.RoleEQ(entuser.RoleOrgAdmin)).
		OnlyID(ctx)
}
