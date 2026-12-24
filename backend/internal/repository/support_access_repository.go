package repository // Part of the "repository" package

// Imports
import (
	"context"
	"time"

	// Imports
	"projectsphere/ent"
	entproject "projectsphere/ent/project"
	support "projectsphere/ent/supportaccessgrant"
	enttask "projectsphere/ent/task"
	enttenant "projectsphere/ent/tenant"
	entuser "projectsphere/ent/user"
)

// Data shape: support access repository
type SupportAccessRepository struct {
	client *ent.Client
}

// Create a new support access repository
func NewSupportAccessRepository(client *ent.Client) *SupportAccessRepository {
	// Return the result
	return &SupportAccessRepository{client: client}
}

// REPOSITORY: Add a new record
func (r *SupportAccessRepository) Create(ctx context.Context, tenantID, grantedByID int, reason string, expiresAt time.Time) (*ent.SupportAccessGrant, error) {
	// Start building a new row
	c := r.client.SupportAccessGrant.Create().

		// Set tenant ID
		SetTenantID(tenantID).

		// Set granted by ID
		SetGrantedByID(grantedByID).

		// Set expires at
		SetExpiresAt(expiresAt)

	// Check the condition
	if reason != "" {
		c.SetReason(reason)
	}

	// Return the result
	return c.Save(ctx)
}

// Active
func (r *SupportAccessRepository) Active(ctx context.Context, tenantID int, now time.Time) (*ent.SupportAccessGrant, error) {
	// Start a database query
	grant, err := r.client.SupportAccessGrant.Query().

		// Filter the rows (WHERE)
		Where(
			support.TenantIDEQ(tenantID),
			support.RevokedAtIsNil(),
			support.ExpiresAtGT(now),
		).

		// Sort the rows
		Order(ent.Desc(support.FieldExpiresAt), ent.Desc(support.FieldID)).
		First(ctx)

	// Check the condition
	if ent.IsNotFound(err) {
		// Return the result
		return nil, nil
	}

	// Return the result
	return grant, err
}

// Status
func (r *SupportAccessRepository) Status(ctx context.Context, tenantID int, now time.Time) (*ent.SupportAccessGrant, error) {
	// Start a database query
	grant, err := r.client.SupportAccessGrant.Query().

		// Filter the rows (WHERE)
		Where(support.TenantIDEQ(tenantID)).

		// Sort the rows
		Order(ent.Desc(support.FieldCreatedAt), ent.Desc(support.FieldID)).
		First(ctx)

	// Check the condition
	if ent.IsNotFound(err) {
		// Return the result
		return nil, nil
	}

	// Return the result
	return grant, err
}

// REPOSITORY: Cancel support access
func (r *SupportAccessRepository) Revoke(ctx context.Context, tenantID, revokedByID int, now time.Time) (int, error) {
	// Return the result
	return r.client.SupportAccessGrant.Update().

		// Filter the rows (WHERE)
		Where(
			support.TenantIDEQ(tenantID),
			support.RevokedAtIsNil(),
			support.ExpiresAtGT(now),
		).

		// Set revoked at
		SetRevokedAt(now).

		// Set revoked by ID
		SetRevokedByID(revokedByID).

		// Save to the database
		Save(ctx)
}

// Data shape: support view
type SupportView struct {
	Tenant       *ent.Tenant // Field: tenant
	UserCount    int         // Field: user count
	ProjectCount int         // Field: project count
	TaskCount    int         // Field: task count
}

// View
func (r *SupportAccessRepository) View(ctx context.Context, tenantID int) (*SupportView, error) {
	// Start a database query
	tenant, err := r.client.Tenant.Query().Where(enttenant.IDEQ(tenantID)).Only(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Start a database query
	users, err := r.client.User.Query().Where(entuser.TenantIDEQ(tenantID)).Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Start a database query
	projects, err := r.client.Project.Query().Where(entproject.TenantID(tenantID)).Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Start a database query
	tasks, err := r.client.Task.Query().Where(enttask.TenantID(tenantID)).Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Return the result
	return &SupportView{Tenant: tenant, UserCount: users, ProjectCount: projects, TaskCount: tasks}, nil
}
