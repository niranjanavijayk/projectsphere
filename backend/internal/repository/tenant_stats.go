package repository

import (
	"context"

	enttenant "projectsphere/ent/tenant"
)

// CountAll is used by the Super Admin dashboard.
func (r *TenantRepository) CountAll(ctx context.Context) (int, error) {
	return r.client.Tenant.Query().Count(ctx)
}

func (r *TenantRepository) CountByStatus(ctx context.Context, status enttenant.Status) (int, error) {
	return r.client.Tenant.Query().Where(enttenant.StatusEQ(status)).Count(ctx)
}
