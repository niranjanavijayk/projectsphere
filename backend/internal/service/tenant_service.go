package service // Part of the "service" package

// Imports
import (
	"context"

	// Imports
	"projectsphere/ent"
	enttenant "projectsphere/ent/tenant"
	"projectsphere/internal/repository"
)

// Data shape: tenant service
type TenantService struct {
	tenants *repository.TenantRepository
	audit   *AuditService
}

// Create a new tenant service
func NewTenantService(tenants *repository.TenantRepository, audit *AuditService) *TenantService {
	// Return the result
	return &TenantService{tenants: tenants, audit: audit}
}

// Create: actorID is the Super Admin who made the call (used only for the platform audit log).
func (s *TenantService) Create(ctx context.Context, actorID int, input repository.CreateTenantInput) (int, error) {
	// Check the condition
	if _, err := hashStrong(input.OrgAdminPassword); err != nil {
		// Return the result
		return 0, err
	}

	// Call create with org admin, get tenant
	tenant, err := s.tenants.CreateWithOrgAdmin(ctx, input)

	// Stop if something failed
	if err != nil {
		// Return the result
		return 0, err
	}
	// Write an audit log line
	s.audit.RecordPlatform(ctx, actorID, "tenant.created", "tenant", tenant.ID,
		map[string]any{"name": tenant.Name, "code": tenant.Code})

	// Return the result
	return tenant.ID, nil
}

// TenantFilter lets handlers filter without importing the repository.
type TenantFilter = repository.TenantFilter

// SERVICE: Get a page of records
func (s *TenantService) List(ctx context.Context, limit, offset int, filter repository.TenantFilter) ([]*ent.Tenant, int, error) {
	// Return the result
	return s.tenants.List(ctx, limit, offset, filter)
}

// SERVICE: Activate or deactivate
func (s *TenantService) SetStatus(ctx context.Context, actorID, id int, active bool) (*ent.Tenant, error) {
	// Keep a value in status
	status := enttenant.StatusInactive

	// Keep a value in action
	action := "tenant.deactivated"

	// Check the condition
	if active {
		// Keep a value in status
		status = enttenant.StatusActive

		// Keep a value in action
		action = "tenant.activated"
	}

	// Call set status, get tenant
	tenant, err := s.tenants.SetStatus(ctx, id, status)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}
	// Write an audit log line
	s.audit.RecordPlatform(ctx, actorID, action, "tenant", tenant.ID, map[string]any{"name": tenant.Name})

	// Return the result
	return tenant, nil
}

// Profile returns the caller's own organization; the ID comes from the token.
func (s *TenantService) Profile(ctx context.Context, a Actor) (*ent.Tenant, error) {
	// Return the result
	return s.tenants.Get(ctx, a.TenantID)
}

// SERVICE: Edit organization details
func (s *TenantService) UpdateProfile(ctx context.Context, a Actor, name, contactName, contactEmail string) (*ent.Tenant, error) {
	// Return the result
	return s.tenants.UpdateProfile(ctx, a.TenantID, name, contactName, contactEmail)
}
