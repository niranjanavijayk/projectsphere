package repository

import (
	"context"
	"fmt"

	"projectsphere/ent"
	enttenant "projectsphere/ent/tenant"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
)

type TenantRepository struct {
	client *ent.Client
}

func NewTenantRepository(client *ent.Client) *TenantRepository {
	return &TenantRepository{client: client}
}

type CreateTenantInput struct {
	Name             string
	Code             string
	ContactName      string
	ContactEmail     string
	OrgAdminName     string
	OrgAdminEmail    string
	OrgAdminPassword string
}

func (r *TenantRepository) CreateWithOrgAdmin(ctx context.Context, input CreateTenantInput) (*ent.Tenant, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	tenant, err := tx.Client().Tenant.Create().
		SetName(input.Name).
		SetCode(input.Code).
		SetNillableContactName(stringPointer(input.ContactName)).
		SetContactEmail(input.ContactEmail).
		SetStatus(enttenant.StatusActive).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	passwordHash, err := auth.HashPassword(input.OrgAdminPassword)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	_, err = tx.Client().User.Create().
		SetTenantID(tenant.ID).
		SetName(input.OrgAdminName).
		SetEmail(input.OrgAdminEmail).
		SetPasswordHash(passwordHash).
		SetRole(entuser.RoleOrgAdmin).
		SetIsActive(true).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("create tenant org admin: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return tenant, nil
}

// TenantFilter narrows and orders the organization list.
type TenantFilter struct {
	Search, Status, Sort string
	Desc                 bool
}

func (r *TenantRepository) List(ctx context.Context, limit, offset int, f TenantFilter) ([]*ent.Tenant, int, error) {
	query := r.client.Tenant.Query()
	if f.Search != "" {
		query = query.Where(enttenant.Or(enttenant.NameContainsFold(f.Search), enttenant.CodeContainsFold(f.Search)))
	}
	if f.Status == "active" || f.Status == "inactive" {
		query = query.Where(enttenant.StatusEQ(enttenant.Status(f.Status)))
	}
	count, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	field := enttenant.FieldName
	if f.Sort == "created_at" {
		field = enttenant.FieldCreatedAt
	}
	order := ent.Asc(field)
	if f.Desc {
		order = ent.Desc(field)
	}
	tenants, err := query.Order(order).Limit(limit).Offset(offset).All(ctx)
	return tenants, count, err
}

func (r *TenantRepository) SetStatus(ctx context.Context, id int, status enttenant.Status) (*ent.Tenant, error) {
	return r.client.Tenant.UpdateOneID(id).SetStatus(status).Save(ctx)
}

func stringPointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// Get returns one organization.
func (r *TenantRepository) Get(ctx context.Context, id int) (*ent.Tenant, error) {
	return r.client.Tenant.Get(ctx, id)
}

// UpdateProfile changes the fields an organization may edit about itself.
func (r *TenantRepository) UpdateProfile(ctx context.Context, id int, name, contactName, contactEmail string) (*ent.Tenant, error) {
	return r.client.Tenant.UpdateOneID(id).SetName(name).SetContactName(contactName).SetContactEmail(contactEmail).Save(ctx)
}
