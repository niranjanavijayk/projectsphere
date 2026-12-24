package repository // Part of the "repository" package

// Imports
import (
	"context"
	"fmt"

	// Imports
	"projectsphere/ent"
	enttenant "projectsphere/ent/tenant"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
)

// Data shape: tenant repository
type TenantRepository struct {
	client *ent.Client
}

// Create a new tenant repository
func NewTenantRepository(client *ent.Client) *TenantRepository {
	// Return the result
	return &TenantRepository{client: client}
}

// Data shape: create tenant input
type CreateTenantInput struct {
	Name             string // Field: name
	Code             string // Field: code
	ContactName      string // Field: contact name
	ContactEmail     string // Field: contact email
	OrgAdminName     string // Field: org admin name
	OrgAdminEmail    string // Field: org admin email
	OrgAdminPassword string // Field: org admin password
}

// Create with org admin
func (r *TenantRepository) CreateWithOrgAdmin(ctx context.Context, input CreateTenantInput) (*ent.Tenant, error) {
	// TRANSACTION: organization and its admin are saved together
	tx, err := r.client.Tx(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Start building a new row
	tenant, err := tx.Client().Tenant.Create().

		// Set name
		SetName(input.Name).

		// Set code
		SetCode(input.Code).

		// Set nillable contact name
		SetNillableContactName(stringPointer(input.ContactName)).

		// Set contact email
		SetContactEmail(input.ContactEmail).

		// Set status
		SetStatus(enttenant.StatusActive).

		// Save to the database
		Save(ctx)

	// Stop if something failed
	if err != nil {
		//   comes from rollback
		_ = tx.Rollback()

		// Return the error to the caller
		return nil, err
	}

	// Call hash password, get password hash
	passwordHash, err := auth.HashPassword(input.OrgAdminPassword)

	// Stop if something failed
	if err != nil {
		//   comes from rollback
		_ = tx.Rollback()

		// Return the error to the caller
		return nil, err
	}

	// Start building a new row
	_, err = tx.Client().User.Create().

		// Set tenant ID
		SetTenantID(tenant.ID).

		// Set name
		SetName(input.OrgAdminName).

		// Set email
		SetEmail(input.OrgAdminEmail).

		// Set password hash
		SetPasswordHash(passwordHash).

		// Set role
		SetRole(entuser.RoleOrgAdmin).

		// Set is active
		SetIsActive(true).

		// Save to the database
		Save(ctx)

	// Stop if something failed
	if err != nil {
		//   comes from rollback
		_ = tx.Rollback()

		// Return the result
		return nil, fmt.Errorf("create tenant org admin: %w", err)
	}

	// Run it and check for an error
	if err := tx.Commit(); err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Return the result
	return tenant, nil
}

// TenantFilter narrows and orders the organization list.
type TenantFilter struct {
	Search, Status, Sort string
	Desc                 bool // Field: desc
}

// REPOSITORY: Get a page of records
func (r *TenantRepository) List(ctx context.Context, limit, offset int, f TenantFilter) ([]*ent.Tenant, int, error) {
	// Start a database query
	query := r.client.Tenant.Query()

	// Check the condition
	if f.Search != "" {
		// Query comes from where
		query = query.Where(enttenant.Or(enttenant.NameContainsFold(f.Search), enttenant.CodeContainsFold(f.Search)))
	}

	// Check the condition
	if f.Status == "active" || f.Status == "inactive" {
		// Query comes from where
		query = query.Where(enttenant.StatusEQ(enttenant.Status(f.Status)))
	}

	// Call clone, get count
	count, err := query.Clone().Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Keep a value in field
	field := enttenant.FieldName

	// Check the condition
	if f.Sort == "created_at" {
		// Keep a value in field
		field = enttenant.FieldCreatedAt
	}

	// Order comes from asc
	order := ent.Asc(field)

	// Check the condition
	if f.Desc {
		// Order comes from desc
		order = ent.Desc(field)
	}

	// Call order, get tenants
	tenants, err := query.Order(order).Limit(limit).Offset(offset).All(ctx)

	// Return the result
	return tenants, count, err
}

// REPOSITORY: Activate or deactivate
func (r *TenantRepository) SetStatus(ctx context.Context, id int, status enttenant.Status) (*ent.Tenant, error) {
	// Return the result
	return r.client.Tenant.UpdateOneID(id).SetStatus(status).Save(ctx)
}

// String pointer
func stringPointer(value string) *string {
	// Check the condition
	if value == "" {
		return nil // Finished with no error
	}

	// Return the result
	return &value
}

// Get returns one organization.
func (r *TenantRepository) Get(ctx context.Context, id int) (*ent.Tenant, error) {
	// Return the result
	return r.client.Tenant.Get(ctx, id)
}

// UpdateProfile changes the fields an organization may edit about itself.
func (r *TenantRepository) UpdateProfile(ctx context.Context, id int, name, contactName, contactEmail string) (*ent.Tenant, error) {
	// Return the result
	return r.client.Tenant.UpdateOneID(id).SetName(name).SetContactName(contactName).SetContactEmail(contactEmail).Save(ctx)
}
