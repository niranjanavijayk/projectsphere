package service

import (
	"context"
	"log/slog"

	"projectsphere/ent"
	"projectsphere/internal/repository"
)

type AuditService struct {
	audit *repository.AuditRepository
}

func NewAuditService(audit *repository.AuditRepository) *AuditService {
	return &AuditService{audit: audit}
}

type AuditListFilter struct {
	EntityType string
	EntityID   *int
	ActorID    *int
}

func idPtr(id int) *int {
	if id <= 0 {
		return nil
	}
	return &id
}

// Record writes one line of tenant history ("who did what").
// It must never break the real request, so a failure is only logged.
// It is safe to call on a nil *AuditService (handy for small unit tests).
func (s *AuditService) Record(ctx context.Context, a Actor, action, entityType string, entityID int, details map[string]any) {
	if s == nil {
		return
	}
	tenantID, actorID := a.TenantID, a.UserID
	s.write(ctx, repository.AuditEntry{
		TenantID:   &tenantID,
		ActorID:    &actorID,
		Action:     action,
		EntityType: entityType,
		EntityID:   idPtr(entityID),
		Details:    details,
	})
}

// RecordPlatform logs a Super Admin action. It has NO tenant id, so it never
// shows up in any tenant's own audit log.
func (s *AuditService) RecordPlatform(ctx context.Context, actorID int, action, entityType string, entityID int, details map[string]any) {
	if s == nil {
		return
	}
	s.write(ctx, repository.AuditEntry{
		ActorID:    idPtr(actorID),
		Action:     action,
		EntityType: entityType,
		EntityID:   idPtr(entityID),
		Details:    details,
	})
}

func (s *AuditService) write(ctx context.Context, e repository.AuditEntry) {
	if err := s.audit.Create(ctx, e); err != nil {
		slog.Error("audit log write failed", "error", err, "action", e.Action)
	}
}

func (f AuditListFilter) toRepo() repository.AuditFilter {
	return repository.AuditFilter{EntityType: f.EntityType, EntityID: f.EntityID, ActorID: f.ActorID}
}

// List is the tenant audit trail. Only Org Admins may read it.
func (s *AuditService) List(ctx context.Context, a Actor, f AuditListFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	if !a.IsOrgAdmin() {
		return nil, 0, forbidden("only organization admins can view the audit log")
	}
	if o.Sort == "" {
		o.Sort, o.Desc = "created_at", true
	}
	items, total, err := s.audit.ListInTenant(ctx, a.TenantID, f.toRepo(), o)
	return items, total, translate(err)
}

// ListPlatform is the Super Admin activity feed (platform actions only).
func (s *AuditService) ListPlatform(ctx context.Context, f AuditListFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	if o.Sort == "" {
		o.Sort, o.Desc = "created_at", true
	}
	items, total, err := s.audit.ListPlatform(ctx, f.toRepo(), o)
	return items, total, translate(err)
}

// Recent feeds the dashboard "recent activity" box.
func (s *AuditService) Recent(ctx context.Context, a Actor, limit int) ([]*ent.AuditLog, error) {
	items, err := s.audit.RecentInTenant(ctx, a.TenantID, limit)
	return items, translate(err)
}
