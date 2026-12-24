package repository // Part of the "repository" package

// Imports
import (
	"context"

	// Imports
	"projectsphere/ent"
	"projectsphere/ent/auditlog"
	"projectsphere/ent/predicate"
)

// Data shape: audit repository
type AuditRepository struct {
	client *ent.Client
}

// Create a new audit repository
func NewAuditRepository(client *ent.Client) *AuditRepository {
	// Return the result
	return &AuditRepository{client: client}
}

// AuditEntry is one line of history. TenantID is nil for platform (Super Admin) actions.
type AuditEntry struct {
	TenantID   *int           // Field: tenant ID
	ActorID    *int           // Field: actor ID
	Action     string         // Field: action
	EntityType string         // Field: entity type
	EntityID   *int           // Field: entity ID
	Details    map[string]any // Field: details
}

// Data shape: audit filter
type AuditFilter struct {
	EntityType string // Field: entity type
	EntityID   *int   // Field: entity ID
	ActorID    *int   // Field: actor ID
}

var auditSortFields = map[string]string{
	"created_at": auditlog.FieldCreatedAt,
	"action":     auditlog.FieldAction,
}

// REPOSITORY: Add a new record
func (r *AuditRepository) Create(ctx context.Context, e AuditEntry) error {
	// Start building a new row
	c := r.client.AuditLog.Create().

		// Set nillable tenant ID
		SetNillableTenantID(e.TenantID).

		// Set nillable actor ID
		SetNillableActorID(e.ActorID).

		// Set action
		SetAction(e.Action).

		// Set entity type
		SetEntityType(e.EntityType).

		// Set nillable entity ID
		SetNillableEntityID(e.EntityID)

	// Was details sent?
	if e.Details != nil {
		c.SetDetails(e.Details)
	}

	// Call save, get
	_, err := c.Save(ctx)
	return err // Return the error to the caller
}

// List
func (r *AuditRepository) list(ctx context.Context, base predicate.AuditLog, f AuditFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	// Keep a value in preds
	preds := []predicate.AuditLog{base}

	// Check the condition
	if f.EntityType != "" {
		// Preds comes from append
		preds = append(preds, auditlog.EntityTypeEQ(f.EntityType))
	}

	// Was entity ID sent?
	if f.EntityID != nil {
		// Preds comes from append
		preds = append(preds, auditlog.EntityIDEQ(*f.EntityID))
	}

	// Was actor ID sent?
	if f.ActorID != nil {
		// Preds comes from append
		preds = append(preds, auditlog.ActorIDEQ(*f.ActorID))
	}

	// Start a database query
	total, err := r.client.AuditLog.Query().Where(preds...).Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Start a database query
	items, err := r.client.AuditLog.Query().

		// Filter the rows (WHERE)
		Where(preds...).

		// Sort the rows
		Order(orderBy(auditSortFields, o.Sort, auditlog.FieldCreatedAt, o.Desc), ent.Desc(auditlog.FieldID)).

		// How many rows
		Limit(o.Limit).

		// How many to skip
		Offset(o.Offset).

		// Run it and get all rows
		All(ctx)

	// Return the result
	return items, total, err
}

// ListInTenant only ever returns rows of this tenant.
func (r *AuditRepository) ListInTenant(ctx context.Context, tenantID int, f AuditFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	// Return the result
	return r.list(ctx, auditlog.TenantIDEQ(tenantID), f, o)
}

// ListPlatform returns only platform-level rows (no tenant). Tenant business history is never included.
func (r *AuditRepository) ListPlatform(ctx context.Context, f AuditFilter, o ListOptions) ([]*ent.AuditLog, int, error) {
	// Return the result
	return r.list(ctx, auditlog.TenantIDIsNil(), f, o)
}

// RecentInTenant is used by the dashboard "recent activity" box.
func (r *AuditRepository) RecentInTenant(ctx context.Context, tenantID, limit int) ([]*ent.AuditLog, error) {
	// Return the result
	return r.client.AuditLog.Query().

		// Filter the rows (WHERE)
		Where(auditlog.TenantIDEQ(tenantID)).

		// Sort the rows
		Order(ent.Desc(auditlog.FieldCreatedAt), ent.Desc(auditlog.FieldID)).

		// How many rows
		Limit(limit).

		// Run it and get all rows
		All(ctx)
}
