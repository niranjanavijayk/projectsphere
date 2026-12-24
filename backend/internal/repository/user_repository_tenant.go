package repository // Part of the "repository" package

// Imports
import (
	"context"

	// Imports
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

// Data shape: user filter
type UserFilter struct {
	Role   *entuser.Role // Field: role
	Active *bool         // Field: active
}

// Data shape: new user
type NewUser struct {
	Name         string       // Field: name
	Email        string       // Field: email
	PasswordHash string       // Field: password hash
	Role         entuser.Role // Field: role
}

// Data shape: user patch
type UserPatch struct {
	Name     *string       // Field: name
	Role     *entuser.Role // Field: role
	IsActive *bool         // Field: is active
}

// List in tenant
func (r *UserRepository) ListInTenant(ctx context.Context, tenantID int, f UserFilter, o ListOptions) ([]*ent.User, int, error) {
	// Keep a value in preds
	preds := []predicate.User{entuser.TenantID(tenantID)}

	// Check the condition
	if o.Q != "" {
		// Preds comes from append
		preds = append(preds, entuser.Or(entuser.NameContainsFold(o.Q), entuser.EmailContainsFold(o.Q)))
	}

	// Was role sent?
	if f.Role != nil {
		// Preds comes from append
		preds = append(preds, entuser.RoleEQ(*f.Role))
	}

	// Was active sent?
	if f.Active != nil {
		// Preds comes from append
		preds = append(preds, entuser.IsActiveEQ(*f.Active))
	}

	// Start a database query
	total, err := r.client.User.Query().Where(preds...).Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Start a database query
	items, err := r.client.User.Query().

		// Filter the rows (WHERE)
		Where(preds...).

		// Sort the rows
		Order(orderBy(userSortFields, o.Sort, entuser.FieldName, o.Desc), ent.Asc(entuser.FieldID)).

		// How many rows
		Limit(o.Limit).

		// How many to skip
		Offset(o.Offset).

		// Run it and get all rows
		All(ctx)

	// Return the result
	return items, total, err
}

// Get in tenant
func (r *UserRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.User, error) {
	// Return the result
	return r.client.User.Query().Where(entuser.ID(id), entuser.TenantID(tenantID)).Only(ctx)
}

// Create in tenant
func (r *UserRepository) CreateInTenant(ctx context.Context, tenantID int, in NewUser) (*ent.User, error) {
	// Return the result
	return r.client.User.Create().

		// Set tenant ID
		SetTenantID(tenantID).

		// Set name
		SetName(in.Name).

		// Set email
		SetEmail(in.Email).

		// Set password hash
		SetPasswordHash(in.PasswordHash).

		// Set role
		SetRole(in.Role).

		// Set is active
		SetIsActive(true).

		// Save to the database
		Save(ctx)
}

// Update in tenant
func (r *UserRepository) UpdateInTenant(ctx context.Context, tenantID, id int, p UserPatch) (*ent.User, error) {
	// GetInTenant proves the user belongs to this tenant before we touch it.
	u, err := r.GetInTenant(ctx, tenantID, id)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Upd comes from update one ID
	upd := r.client.User.UpdateOneID(u.ID)

	// Was name sent?
	if p.Name != nil {
		upd.SetName(*p.Name)
	}

	// Was role sent?
	if p.Role != nil {
		upd.SetRole(*p.Role)
	}

	// Was is active sent?
	if p.IsActive != nil {
		upd.SetIsActive(*p.IsActive)
	}

	// Return the result
	return upd.Save(ctx)
}
