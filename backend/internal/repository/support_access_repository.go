package repository

import (
	"context"
	"time"

	"projectsphere/ent"
	entproject "projectsphere/ent/project"
	support "projectsphere/ent/supportaccessgrant"
	enttask "projectsphere/ent/task"
	enttenant "projectsphere/ent/tenant"
	entuser "projectsphere/ent/user"
)

type SupportAccessRepository struct {
	client *ent.Client
}

func NewSupportAccessRepository(client *ent.Client) *SupportAccessRepository {
	return &SupportAccessRepository{client: client}
}

func (r *SupportAccessRepository) Create(ctx context.Context, tenantID, grantedByID int, reason string, expiresAt time.Time) (*ent.SupportAccessGrant, error) {
	c := r.client.SupportAccessGrant.Create().
		SetTenantID(tenantID).
		SetGrantedByID(grantedByID).
		SetExpiresAt(expiresAt)
	if reason != "" {
		c.SetReason(reason)
	}
	return c.Save(ctx)
}

func (r *SupportAccessRepository) Active(ctx context.Context, tenantID int, now time.Time) (*ent.SupportAccessGrant, error) {
	grant, err := r.client.SupportAccessGrant.Query().
		Where(
			support.TenantIDEQ(tenantID),
			support.RevokedAtIsNil(),
			support.ExpiresAtGT(now),
		).
		Order(ent.Desc(support.FieldExpiresAt), ent.Desc(support.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return grant, err
}

func (r *SupportAccessRepository) Status(ctx context.Context, tenantID int, now time.Time) (*ent.SupportAccessGrant, error) {
	grant, err := r.client.SupportAccessGrant.Query().
		Where(support.TenantIDEQ(tenantID)).
		Order(ent.Desc(support.FieldCreatedAt), ent.Desc(support.FieldID)).
		First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return grant, err
}

func (r *SupportAccessRepository) Revoke(ctx context.Context, tenantID, revokedByID int, now time.Time) (int, error) {
	return r.client.SupportAccessGrant.Update().
		Where(
			support.TenantIDEQ(tenantID),
			support.RevokedAtIsNil(),
			support.ExpiresAtGT(now),
		).
		SetRevokedAt(now).
		SetRevokedByID(revokedByID).
		Save(ctx)
}

type SupportView struct {
	Tenant       *ent.Tenant
	UserCount    int
	ProjectCount int
	TaskCount    int
}

func (r *SupportAccessRepository) View(ctx context.Context, tenantID int) (*SupportView, error) {
	tenant, err := r.client.Tenant.Query().Where(enttenant.IDEQ(tenantID)).Only(ctx)
	if err != nil {
		return nil, err
	}
	users, err := r.client.User.Query().Where(entuser.TenantIDEQ(tenantID)).Count(ctx)
	if err != nil {
		return nil, err
	}
	projects, err := r.client.Project.Query().Where(entproject.TenantID(tenantID)).Count(ctx)
	if err != nil {
		return nil, err
	}
	tasks, err := r.client.Task.Query().Where(enttask.TenantID(tenantID)).Count(ctx)
	if err != nil {
		return nil, err
	}
	return &SupportView{Tenant: tenant, UserCount: users, ProjectCount: projects, TaskCount: tasks}, nil
}
