package repository // Part of the "repository" package

// Imports
import (
	"context"
	"time"

	// Imports
	"projectsphere/ent"
	"projectsphere/ent/predicate"
	entproject "projectsphere/ent/project"
	entpm "projectsphere/ent/projectmember"
)

// Data shape: project repository
type ProjectRepository struct {
	client *ent.Client
}

// Create a new project repository
func NewProjectRepository(client *ent.Client) *ProjectRepository {
	// Return the result
	return &ProjectRepository{client: client}
}

var projectSortFields = map[string]string{
	"name":       entproject.FieldName,
	"status":     entproject.FieldStatus,
	"start_date": entproject.FieldStartDate,
	"end_date":   entproject.FieldEndDate,
	"created_at": entproject.FieldCreatedAt,
}

// Data shape: project filter
type ProjectFilter struct {
	Status *entproject.Status // Field: status
	// VisibleTo limits the list to projects this user manages or belongs to.
	// nil means "no limit" (used for Org Admins).
	VisibleTo *int // Field: visible to
}

// Data shape: project input
type ProjectInput struct {
	Name        string              // Field: name
	Description string              // Field: description
	Status      entproject.Status   // empty = database default
	Priority    entproject.Priority // Field: priority
	StartDate   *time.Time          // Field: start date
	EndDate     *time.Time          // Field: end date
	ManagerID   int                 // Field: manager ID
}

// Data shape: project patch
type ProjectPatch struct {
	Name           *string              // Field: name
	Description    *string              // Field: description
	Status         *entproject.Status   // Field: status
	Priority       *entproject.Priority // Field: priority
	StartDate      *time.Time           // Field: start date
	EndDate        *time.Time           // Field: end date
	ClearStartDate bool                 // Field: clear start date
	ClearEndDate   bool                 // Field: clear end date
	ManagerID      *int                 // Field: manager ID
}

// List in tenant
func (r *ProjectRepository) ListInTenant(ctx context.Context, tenantID int, f ProjectFilter, o ListOptions) ([]*ent.Project, int, error) {
	// Keep a value in preds
	preds := []predicate.Project{entproject.TenantID(tenantID)}

	// Check the condition
	if o.Q != "" {
		// Preds comes from append
		preds = append(preds, entproject.NameContainsFold(o.Q))
	}

	// Was status sent?
	if f.Status != nil {
		// Preds comes from append
		preds = append(preds, entproject.StatusEQ(*f.Status))
	}

	// Was visible to sent?
	if f.VisibleTo != nil {
		// Keep a value in uid
		uid := *f.VisibleTo

		// Preds comes from append
		preds = append(preds, entproject.Or(
			entproject.ManagerID(uid),
			entproject.HasMembersWith(entpm.UserID(uid)),
		))
	}

	// Start a database query
	total, err := r.client.Project.Query().Where(preds...).Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Start a database query
	items, err := r.client.Project.Query().

		// Filter the rows (WHERE)
		Where(preds...).

		// Sort the rows
		Order(orderBy(projectSortFields, o.Sort, entproject.FieldCreatedAt, o.Desc), ent.Asc(entproject.FieldID)).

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
func (r *ProjectRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.Project, error) {
	// Return the result
	return r.client.Project.Query().Where(entproject.ID(id), entproject.TenantID(tenantID)).Only(ctx)
}

// NameExists reports whether this tenant already has a project with this name (ignoring case).
func (r *ProjectRepository) NameExists(ctx context.Context, tenantID int, name string) (bool, error) {
	// Return the result
	return r.client.Project.Query().

		// Filter the rows (WHERE)
		Where(entproject.TenantID(tenantID), entproject.NameEqualFold(name)).
		Exist(ctx)
}

// REPOSITORY: Add a new record
func (r *ProjectRepository) Create(ctx context.Context, tenantID int, in ProjectInput) (*ent.Project, error) {
	// Start building a new row
	c := r.client.Project.Create().

		// Set tenant ID
		SetTenantID(tenantID).

		// Set name
		SetName(in.Name).

		// Set description
		SetDescription(in.Description).

		// Set nillable start date
		SetNillableStartDate(in.StartDate).

		// Set nillable end date
		SetNillableEndDate(in.EndDate).

		// Set manager ID
		SetManagerID(in.ManagerID)

	// Check the condition
	if in.Status != "" {
		c.SetStatus(in.Status)
	}

	// Check the condition
	if in.Priority != "" {
		c.SetPriority(in.Priority)
	}

	// Return the result
	return c.Save(ctx)
}

// REPOSITORY: Change a record
func (r *ProjectRepository) Update(ctx context.Context, tenantID, id int, p ProjectPatch) (*ent.Project, error) {
	// Call get in tenant, get existing
	existing, err := r.GetInTenant(ctx, tenantID, id) // tenant check

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Upd comes from update one ID
	upd := r.client.Project.UpdateOneID(existing.ID).

		// Set nillable name
		SetNillableName(p.Name).

		// Set nillable description
		SetNillableDescription(p.Description).

		// Set nillable status
		SetNillableStatus(p.Status).

		// Set nillable priority
		SetNillablePriority(p.Priority).

		// Set nillable manager ID
		SetNillableManagerID(p.ManagerID)

	// Was start date sent?
	if p.StartDate != nil {
		upd.SetStartDate(*p.StartDate)
	}

	// Was end date sent?
	if p.EndDate != nil {
		upd.SetEndDate(*p.EndDate)
	}

	// Check the condition
	if p.ClearStartDate {
		upd.ClearStartDate()
	}

	// Check the condition
	if p.ClearEndDate {
		upd.ClearEndDate()
	}

	// Return the result
	return upd.Save(ctx)
}

// Delete returns how many rows were removed (0 means: not found in this tenant).
func (r *ProjectRepository) Delete(ctx context.Context, tenantID, id int) (int, error) {
	// Return the result
	return r.client.Project.Delete().Where(entproject.ID(id), entproject.TenantID(tenantID)).Exec(ctx)
}

// Is member
func (r *ProjectRepository) IsMember(ctx context.Context, tenantID, projectID, userID int) (bool, error) {
	// Return the result
	return r.client.ProjectMember.Query().

		// Filter the rows (WHERE)
		Where(entpm.TenantID(tenantID), entpm.ProjectID(projectID), entpm.UserID(userID)).
		Exist(ctx)
}

// REPOSITORY: People on a project
func (r *ProjectRepository) ListMembers(ctx context.Context, tenantID, projectID int) ([]*ent.ProjectMember, error) {
	// Return the result
	return r.client.ProjectMember.Query().

		// Filter the rows (WHERE)
		Where(entpm.TenantID(tenantID), entpm.ProjectID(projectID)).
		WithUser().

		// Sort the rows
		Order(ent.Asc(entpm.FieldID)).

		// Run it and get all rows
		All(ctx)
}

// REPOSITORY: Add a person to a project
func (r *ProjectRepository) AddMember(ctx context.Context, tenantID, projectID, userID int) error {
	// Start building a new row
	_, err := r.client.ProjectMember.Create().

		// Set tenant ID
		SetTenantID(tenantID).

		// Set project ID
		SetProjectID(projectID).

		// Set user ID
		SetUserID(userID).

		// Save to the database
		Save(ctx)
	return err // Return the error to the caller
}

// REPOSITORY: Remove a person from a project
func (r *ProjectRepository) RemoveMember(ctx context.Context, tenantID, projectID, userID int) (int, error) {
	// Return the result
	return r.client.ProjectMember.Delete().

		// Filter the rows (WHERE)
		Where(entpm.TenantID(tenantID), entpm.ProjectID(projectID), entpm.UserID(userID)).
		Exec(ctx)
}
