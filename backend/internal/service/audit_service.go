package service // Part of the "service" package

// Imports
import (
	"context"
	"log/slog"

	// Imports
	"projectsphere/ent"
	"projectsphere/internal/repository"
)

// Data shape: audit service
type AuditService struct {
	audit *repository.AuditRepository
}

// Create a new audit service
func NewAuditService(audit *repository.AuditRepository) *AuditService {
	// Return the result
	return &AuditService{audit: audit}
}

// Data shape: audit list filter
type AuditListFilter struct {
	EntityType string // Field: entity type
	EntityID   *int   // Field: entity ID
	ActorID    *int   // Field: actor ID
}

// Id ptr
func idPtr(id int) *int {
	// Check the condition
	if id <= 0 {
		return nil // Finished with no error
	}

	// Return the result
	return &id
}

// Record writes one line of tenant history ("who did what").
// It must never break the real request, so a failure is only logged.
// It is safe to call on a nil *AuditService (handy for small unit tests).
// Audit log: who did what
func (s *AuditService) Record(ctx context.Context, a Actor, action, entityType string, entityID int, details map[string]any) {
	// Check the condition
	if s == nil {
		// Stop here
		return
	}
	tenantID, actorID := a.TenantID, a.UserID
	s.write(ctx, repository.AuditEntry{
		TenantID:   &tenantID,       // Fill in tenant ID
		ActorID:    &actorID,        // Fill in actor ID
		Action:     action,          // Fill in action
		EntityType: entityType,      // Fill in entity type
		EntityID:   idPtr(entityID), // Fill in entity ID
		Details:    details,         // Fill in details
	})
}

// RecordPlatform logs a Super Admin action. It has NO tenant id, so it never
// shows up in any tenant's own audit log.
func (s *AuditService) RecordPlatform(ctx context.Context, actorID int, action, entityType string, entityID int, details map[string]any) {
	// Check the condition
	if s == nil {
		// Stop here
		return
	}
	s.write(ctx, repository.AuditEntry{
		ActorID:    idPtr(actorID),  // Fill in actor ID
		Action:     action,          // Fill in action
		EntityType: entityType,      // Fill in entity type
		EntityID:   idPtr(entityID), // Fill in entity ID
		Details:    details,         // Fill in details
	})
}

// Write
func (s *AuditService) write(ctx context.Context, e repository.AuditEntry) {
	// Run it and check for an error
	if err := s.audit.Create(ctx, e); err != nil {
		slog.Error("audit log write failed", "error", err, "action", e.Action)
	}
}

// To repo
func (f AuditListFilter) toRepo() repository.AuditFilter {
	// Return the result
	return repository.AuditFilter{EntityType: f.EntityType, EntityID: f.EntityID, ActorID: f.ActorID}
}

// List is the tenant audit trail. Only Org Admins may read it.
func (s *AuditService) List(ctx context.Context, a Actor, f AuditListFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	// Check: is the caller not an Organization Admin?
	if !a.IsOrgAdmin() {
		// Return the result
		return nil, 0, forbidden("only organization admins can view the audit log")
	}

	// Check the condition
	if o.Sort == "" {
		o.Sort, o.Desc = "created_at", true
	}

	// Call list in tenant and get results
	items, total, err := s.audit.ListInTenant(ctx, a.TenantID, f.toRepo(), o)

	// Return the result
	return items, total, translate(err)
}

// ListPlatform is the Super Admin activity feed (platform actions only).
func (s *AuditService) ListPlatform(ctx context.Context, f AuditListFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	// Check the condition
	if o.Sort == "" {
		o.Sort, o.Desc = "created_at", true
	}

	// Call list platform and get results
	items, total, err := s.audit.ListPlatform(ctx, f.toRepo(), o)

	// Return the result
	return items, total, translate(err)
}

// Recent feeds the dashboard "recent activity" box.
func (s *AuditService) Recent(ctx context.Context, a Actor, limit int) ([]*ent.AuditLog, error) {
	// Call recent in tenant, get items
	items, err := s.audit.RecentInTenant(ctx, a.TenantID, limit)

	// Return the result
	return items, translate(err)
}
