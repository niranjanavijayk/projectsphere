package repository // Part of the "repository" package

// Imports
import (
	"context"

	// Imports
	entuser "projectsphere/ent/user"
)

// SetPasswordInTenant updates the hash only if the user is in this tenant AND has an allowed role.
// It returns the number of rows changed (0 = no such user for this caller).
func (r *UserRepository) SetPasswordInTenant(ctx context.Context, tenantID, id int, hash string, roles ...entuser.Role) (int, error) {
	// Return the result
	return r.client.User.Update().

		// Filter the rows (WHERE)
		Where(entuser.ID(id), entuser.TenantID(tenantID), entuser.RoleIn(roles...)).

		// Set password hash
		SetPasswordHash(hash).

		// Save to the database
		Save(ctx)
}

// Org admin ID
func (r *UserRepository) OrgAdminID(ctx context.Context, tenantID int, email string) (int, error) {
	// Return the result
	return r.client.User.Query().

		// Filter the rows (WHERE)
		Where(entuser.TenantID(tenantID), entuser.EmailEqualFold(email), entuser.RoleEQ(entuser.RoleOrgAdmin)).
		OnlyID(ctx)
}
