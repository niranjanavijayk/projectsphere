package repository

import (
	"context"

	"projectsphere/ent"
	"projectsphere/ent/predicate"
	entuser "projectsphere/ent/user"
)

// Every method below takes tenantID first and puts it in the WHERE clause.
// That is how tenant isolation is enforced at the data layer.

var userSortFields = map[string]string{
	"name":       entuser.FieldName,
	"email":      entuser.FieldEmail,
	"role":       entuser.FieldRole,
	"created_at": entuser.FieldCreatedAt,
}

type UserFilter struct {
	Role   *entuser.Role
	Active *bool
}

type NewUser struct {
	Name         string
	Email        string
	PasswordHash string
	Role         entuser.Role
}

type UserPatch struct {
	Name     *string
	Role     *entuser.Role
	IsActive *bool
}

func (r *UserRepository) ListInTenant(ctx context.Context, tenantID int, f UserFilter, o ListOptions) ([]*ent.User, int, error) {
	preds := []predicate.User{entuser.TenantID(tenantID)}
	if o.Q != "" {
		preds = append(preds, entuser.Or(entuser.NameContainsFold(o.Q), entuser.EmailContainsFold(o.Q)))
	}
	if f.Role != nil {
		preds = append(preds, entuser.RoleEQ(*f.Role))
	}
	if f.Active != nil {
		preds = append(preds, entuser.IsActiveEQ(*f.Active))
	}

	total, err := r.client.User.Query().Where(preds...).Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := r.client.User.Query().
		Where(preds...).
		Order(orderBy(userSortFields, o.Sort, entuser.FieldName, o.Desc), ent.Asc(entuser.FieldID)).
		Limit(o.Limit).
		Offset(o.Offset).
		All(ctx)
	return items, total, err
}

func (r *UserRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.User, error) {
	return r.client.User.Query().Where(entuser.ID(id), entuser.TenantID(tenantID)).Only(ctx)
}

func (r *UserRepository) CreateInTenant(ctx context.Context, tenantID int, in NewUser) (*ent.User, error) {
	return r.client.User.Create().
		SetTenantID(tenantID).
		SetName(in.Name).
		SetEmail(in.Email).
		SetPasswordHash(in.PasswordHash).
		SetRole(in.Role).
		SetIsActive(true).
		Save(ctx)
}

func (r *UserRepository) UpdateInTenant(ctx context.Context, tenantID, id int, p UserPatch) (*ent.User, error) {
	// GetInTenant proves the user belongs to this tenant before we touch it.
	u, err := r.GetInTenant(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	upd := r.client.User.UpdateOneID(u.ID)
	if p.Name != nil {
		upd.SetName(*p.Name)
	}
	if p.Role != nil {
		upd.SetRole(*p.Role)
	}
	if p.IsActive != nil {
		upd.SetIsActive(*p.IsActive)
	}
	return upd.Save(ctx)
}
