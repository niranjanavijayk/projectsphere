package service

import (
	"context"

	"projectsphere/ent"
	enttenant "projectsphere/ent/tenant"
	"projectsphere/internal/repository"
)

type TenantService struct {
	tenants *repository.TenantRepository
	audit   *AuditService
}

func NewTenantService(tenants *repository.TenantRepository, audit *AuditService) *TenantService {
	return &TenantService{tenants: tenants, audit: audit}
}

// Create: actorID is the Super Admin who made the call (used only for the platform audit log).
func (s *TenantService) Create(ctx context.Context, actorID int, input repository.CreateTenantInput) (int, error) {
	if _, err := hashStrong(input.OrgAdminPassword); err != nil {
		return 0, err
	}
	tenant, err := s.tenants.CreateWithOrgAdmin(ctx, input)
	if err != nil {
		return 0, err
	}
	s.audit.RecordPlatform(ctx, actorID, "tenant.created", "tenant", tenant.ID,
		map[string]any{"name": tenant.Name, "code": tenant.Code})
	return tenant.ID, nil
}

// TenantFilter lets handlers filter without importing the repository.
type TenantFilter = repository.TenantFilter

func (s *TenantService) List(ctx context.Context, limit, offset int, filter repository.TenantFilter) ([]*ent.Tenant, int, error) {
	return s.tenants.List(ctx, limit, offset, filter)
}

func (s *TenantService) SetStatus(ctx context.Context, actorID, id int, active bool) (*ent.Tenant, error) {
	status := enttenant.StatusInactive
	action := "tenant.deactivated"
	if active {
		status = enttenant.StatusActive
		action = "tenant.activated"
	}
	tenant, err := s.tenants.SetStatus(ctx, id, status)
	if err != nil {
		return nil, err
	}
	s.audit.RecordPlatform(ctx, actorID, action, "tenant", tenant.ID, map[string]any{"name": tenant.Name})
	return tenant, nil
}

// Profile returns the caller's own organization; the ID comes from the token.
func (s *TenantService) Profile(ctx context.Context, a Actor) (*ent.Tenant, error) {
	return s.tenants.Get(ctx, a.TenantID)
}

func (s *TenantService) UpdateProfile(ctx context.Context, a Actor, name, contactName, contactEmail string) (*ent.Tenant, error) {
	return s.tenants.UpdateProfile(ctx, a.TenantID, name, contactName, contactEmail)
}
