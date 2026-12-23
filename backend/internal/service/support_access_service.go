package service

import (
	"context"
	"time"

	"projectsphere/ent"
	"projectsphere/internal/repository"
)

const MaxSupportAccessMinutes = 24 * 60

type SupportAccessService struct {
	grants *repository.SupportAccessRepository
	audit  *AuditService
}

func NewSupportAccessService(grants *repository.SupportAccessRepository, audit *AuditService) *SupportAccessService {
	return &SupportAccessService{grants: grants, audit: audit}
}

type SupportAccessStatus struct {
	Active    bool      `json:"active"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	Reason    string    `json:"reason,omitempty"`
	Revoked   bool      `json:"revoked"`
}

func (s *SupportAccessService) Grant(ctx context.Context, actor Actor, reason string, expiresInMinutes int) (*ent.SupportAccessGrant, error) {
	if !actor.IsOrgAdmin() || expiresInMinutes < 1 || expiresInMinutes > MaxSupportAccessMinutes {
		return nil, forbidden("invalid support access request")
	}
	if reason == "" {
		reason = "explicit tenant support request"
	}
	expiresAt := time.Now().UTC().Add(time.Duration(expiresInMinutes) * time.Minute)
	grant, err := s.grants.Create(ctx, actor.TenantID, actor.UserID, reason, expiresAt)
	if err != nil {
		return nil, translate(err)
	}
	s.audit.Record(ctx, actor, "support_access.granted", "support_access_grant", grant.ID,
		map[string]any{"expires_at": expiresAt, "reason": reason})
	return grant, nil
}

func (s *SupportAccessService) Status(ctx context.Context, tenantID int) (SupportAccessStatus, error) {
	now := time.Now().UTC()
	grant, err := s.grants.Status(ctx, tenantID, now)
	if err != nil {
		return SupportAccessStatus{}, translate(err)
	}
	if grant == nil {
		return SupportAccessStatus{}, nil
	}
	active := grant.RevokedAt == nil && grant.ExpiresAt.After(now)
	return SupportAccessStatus{
		Active: active, ExpiresAt: grant.ExpiresAt, Reason: grant.Reason, Revoked: grant.RevokedAt != nil,
	}, nil
}

func (s *SupportAccessService) Revoke(ctx context.Context, actor Actor) (bool, error) {
	if !actor.IsOrgAdmin() {
		return false, forbidden("only organization admins can revoke support access")
	}
	now := time.Now().UTC()
	count, err := s.grants.Revoke(ctx, actor.TenantID, actor.UserID, now)
	if err != nil {
		return false, translate(err)
	}
	if count > 0 {
		s.audit.Record(ctx, actor, "support_access.revoked", "support_access_grant", actor.TenantID,
			map[string]any{"revoked_at": now})
	}
	return count > 0, nil
}

func (s *SupportAccessService) View(ctx context.Context, actorID, tenantID int) (*repository.SupportView, error) {
	now := time.Now().UTC()
	grant, err := s.grants.Active(ctx, tenantID, now)
	if err != nil {
		return nil, translate(err)
	}
	if grant == nil {
		return nil, forbidden("support access is not active")
	}
	view, err := s.grants.View(ctx, tenantID)
	if err != nil {
		return nil, translate(err)
	}
	s.audit.RecordPlatform(ctx, actorID, "support_access.viewed", "tenant", tenantID,
		map[string]any{"view": "summary", "accessed_at": now})
	s.audit.Record(ctx, Actor{UserID: actorID, TenantID: tenantID}, "support_access.viewed", "tenant", tenantID,
		map[string]any{"view": "summary", "accessed_at": now})
	return view, nil
}
