package repository // Part of the "repository" package

// Imports
import (
	"context"

	// Imports
	enttenant "projectsphere/ent/tenant"
)

// CountAll is used by the Super Admin dashboard.
func (r *TenantRepository) CountAll(ctx context.Context) (int, error) {
	// Return the result
	return r.client.Tenant.Query().Count(ctx)
}

// Count by status
func (r *TenantRepository) CountByStatus(ctx context.Context, status enttenant.Status) (int, error) {
	// Return the result
	return r.client.Tenant.Query().Where(enttenant.StatusEQ(status)).Count(ctx)
}
