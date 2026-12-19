package service

import (
	"context"

	"projectsphere/ent"
	enttenant "projectsphere/ent/tenant"
	"projectsphere/internal/repository"
)

type TenantService struct {
	tenants *repository.TenantRepository
}

func NewTenantService(tenants *repository.TenantRepository) *TenantService {
	return &TenantService{tenants: tenants}
}

func (s *TenantService) Create(ctx context.Context, input repository.CreateTenantInput) (int, error) {
	tenant, err := s.tenants.CreateWithOrgAdmin(ctx, input)
	if err != nil {
		return 0, err
	}
	return tenant.ID, nil
}

func (s *TenantService) List(ctx context.Context, limit, offset int) ([]*ent.Tenant, int, error) {
	return s.tenants.List(ctx, limit, offset)
}

func (s *TenantService) SetStatus(ctx context.Context, id int, active bool) (*ent.Tenant, error) {
	status := enttenant.StatusInactive
	if active {
		status = enttenant.StatusActive
	}
	return s.tenants.SetStatus(ctx, id, status)
}
