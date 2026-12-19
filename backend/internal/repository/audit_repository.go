package repository

import (
	"context"

	"projectsphere/ent"
	"projectsphere/ent/auditlog"
	"projectsphere/ent/predicate"
)

type AuditRepository struct {
	client *ent.Client
}

func NewAuditRepository(client *ent.Client) *AuditRepository {
	return &AuditRepository{client: client}
}

// AuditEntry is one line of history. TenantID is nil for platform (Super Admin) actions.
type AuditEntry struct {
	TenantID   *int
	ActorID    *int
	Action     string
	EntityType string
	EntityID   *int
	Details    map[string]any
}

type AuditFilter struct {
	EntityType string
	EntityID   *int
	ActorID    *int
}

var auditSortFields = map[string]string{
	"created_at": auditlog.FieldCreatedAt,
	"action":     auditlog.FieldAction,
}

func (r *AuditRepository) Create(ctx context.Context, e AuditEntry) error {
	c := r.client.AuditLog.Create().
		SetNillableTenantID(e.TenantID).
		SetNillableActorID(e.ActorID).
		SetAction(e.Action).
		SetEntityType(e.EntityType).
		SetNillableEntityID(e.EntityID)
	if e.Details != nil {
		c.SetDetails(e.Details)
	}
	_, err := c.Save(ctx)
	return err
}

func (r *AuditRepository) list(ctx context.Context, base predicate.AuditLog, f AuditFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	preds := []predicate.AuditLog{base}
	if f.EntityType != "" {
		preds = append(preds, auditlog.EntityTypeEQ(f.EntityType))
	}
	if f.EntityID != nil {
		preds = append(preds, auditlog.EntityIDEQ(*f.EntityID))
	}
	if f.ActorID != nil {
		preds = append(preds, auditlog.ActorIDEQ(*f.ActorID))
	}
	total, err := r.client.AuditLog.Query().Where(preds...).Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := r.client.AuditLog.Query().
		Where(preds...).
		Order(orderBy(auditSortFields, o.Sort, auditlog.FieldCreatedAt, o.Desc), ent.Desc(auditlog.FieldID)).
		Limit(o.Limit).
		Offset(o.Offset).
		All(ctx)
	return items, total, err
}

// ListInTenant only ever returns rows of this tenant.
func (r *AuditRepository) ListInTenant(ctx context.Context, tenantID int, f AuditFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	return r.list(ctx, auditlog.TenantIDEQ(tenantID), f, o)
}

// ListPlatform returns only platform-level rows (no tenant). Tenant business history is never included.
func (r *AuditRepository) ListPlatform(ctx context.Context, f AuditFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	return r.list(ctx, auditlog.TenantIDIsNil(), f, o)
}

// RecentInTenant is used by the dashboard "recent activity" box.
func (r *AuditRepository) RecentInTenant(ctx context.Context, tenantID, limit int) ([]*ent.AuditLog, error) {
	return r.client.AuditLog.Query().
		Where(auditlog.TenantIDEQ(tenantID)).
		Order(ent.Desc(auditlog.FieldCreatedAt), ent.Desc(auditlog.FieldID)).
		Limit(limit).
		All(ctx)
}
