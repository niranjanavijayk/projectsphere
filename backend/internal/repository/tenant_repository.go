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

func (r *TenantRepository) List(ctx context.Context, limit, offset int) ([]*ent.Tenant, int, error) {
	count, err := r.client.Tenant.Query().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	tenants, err := r.client.Tenant.Query().
		Order(ent.Asc(enttenant.FieldName)).
		Limit(limit).
		Offset(offset).
		All(ctx)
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
