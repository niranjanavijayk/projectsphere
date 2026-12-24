package service // Part of the "service" package

// Imports
import (
	"context"
	"time"

	// Imports
	"projectsphere/ent"
	"projectsphere/internal/repository"
)

const MaxSupportAccessMinutes = 24 * 60

// Data shape: support access service
type SupportAccessService struct {
	grants *repository.SupportAccessRepository
	audit  *AuditService
}

// Create a new support access service
func NewSupportAccessService(grants *repository.SupportAccessRepository, audit *AuditService) *SupportAccessService {
	// Return the result
	return &SupportAccessService{grants: grants, audit: audit}
}

// Data shape: support access status
type SupportAccessStatus struct {
	Active    bool      `json:"active"`               // JSON field "active"
	ExpiresAt time.Time `json:"expires_at,omitempty"` // JSON field "expires_at"
	Reason    string    `json:"reason,omitempty"`     // JSON field "reason"
	Revoked   bool      `json:"revoked"`              // JSON field "revoked"
}

// SERVICE: Allow temporary support access
func (s *SupportAccessService) Grant(ctx context.Context, actor Actor, reason string, expiresInMinutes int) (*ent.SupportAccessGrant, error) {
	// Check the condition
	if !actor.IsOrgAdmin() || expiresInMinutes < 1 || expiresInMinutes > MaxSupportAccessMinutes {
		// Stop with a "forbidden" error
		return nil, forbidden("invalid support access request")
	}

	// Check the condition
	if reason == "" {
		// Keep a value in reason
		reason = "explicit tenant support request"
	}

	// Expires at comes from now
	expiresAt := time.Now().UTC().Add(time.Duration(expiresInMinutes) * time.Minute)

	// Call create, get grant
	grant, err := s.grants.Create(ctx, actor.TenantID, actor.UserID, reason, expiresAt)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}
	// Write an audit log line
	s.audit.Record(ctx, actor, "support_access.granted", "support_access_grant", grant.ID,
		map[string]any{"expires_at": expiresAt, "reason": reason})

	// Return the result
	return grant, nil
}

// Status
func (s *SupportAccessService) Status(ctx context.Context, tenantID int) (SupportAccessStatus, error) {
	// Now comes from now
	now := time.Now().UTC()

	// Call status, get grant
	grant, err := s.grants.Status(ctx, tenantID, now)

	// Stop if something failed
	if err != nil {
		// Return the result
		return SupportAccessStatus{}, translate(err)
	}

	// Check the condition
	if grant == nil {
		// Return the result
		return SupportAccessStatus{}, nil
	}

	// Keep a value in active
	active := grant.RevokedAt == nil && grant.ExpiresAt.After(now)

	// Return the result
	return SupportAccessStatus{
		// Fill in active
		Active: active, ExpiresAt: grant.ExpiresAt, Reason: grant.Reason, Revoked: grant.RevokedAt != nil,
	}, nil
}

// SERVICE: Cancel support access
func (s *SupportAccessService) Revoke(ctx context.Context, actor Actor) (bool, error) {
	// Check the condition
	if !actor.IsOrgAdmin() {
		// Return the result
		return false, forbidden("only organization admins can revoke support access")
	}

	// Now comes from now
	now := time.Now().UTC()

	// Call revoke, get count
	count, err := s.grants.Revoke(ctx, actor.TenantID, actor.UserID, now)

	// Stop if something failed
	if err != nil {
		// Return the result
		return false, translate(err)
	}

	// Check the condition
	if count > 0 {
		// Write an audit log line
		s.audit.Record(ctx, actor, "support_access.revoked", "support_access_grant", actor.TenantID,
			map[string]any{"revoked_at": now})
	}

	// Return the result
	return count > 0, nil
}

// View
func (s *SupportAccessService) View(ctx context.Context, actorID, tenantID int) (*repository.SupportView, error) {
	// Now comes from now
	now := time.Now().UTC()

	// Call active, get grant
	grant, err := s.grants.Active(ctx, tenantID, now)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Check the condition
	if grant == nil {
		// Stop with a "forbidden" error
		return nil, forbidden("support access is not active")
	}

	// Call view, get view
	view, err := s.grants.View(ctx, tenantID)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}
	// Write an audit log line
	s.audit.RecordPlatform(ctx, actorID, "support_access.viewed", "tenant", tenantID,
		map[string]any{"view": "summary", "accessed_at": now})
	// Write an audit log line
	s.audit.Record(ctx, Actor{UserID: actorID, TenantID: tenantID}, "support_access.viewed", "tenant", tenantID,
		map[string]any{"view": "summary", "accessed_at": now})

	// Return the result
	return view, nil
}
