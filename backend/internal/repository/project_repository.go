package repository

import (
	"context"
	"time"

	"projectsphere/ent"
	"projectsphere/ent/predicate"
	entproject "projectsphere/ent/project"
	entpm "projectsphere/ent/projectmember"
)

type ProjectRepository struct {
	client *ent.Client
}

func NewProjectRepository(client *ent.Client) *ProjectRepository {
	return &ProjectRepository{client: client}
}

var projectSortFields = map[string]string{
	"name":       entproject.FieldName,
	"status":     entproject.FieldStatus,
	"start_date": entproject.FieldStartDate,
	"end_date":   entproject.FieldEndDate,
	"created_at": entproject.FieldCreatedAt,
}

type ProjectFilter struct {
	Status *entproject.Status
	// VisibleTo limits the list to projects this user manages or belongs to.
	// nil means "no limit" (used for Org Admins).
	VisibleTo *int
}

type ProjectInput struct {
	Name        string
	Description string
	Status      entproject.Status // empty = database default
	Priority    entproject.Priority
	StartDate   *time.Time
	EndDate     *time.Time
	ManagerID   int
}

type ProjectPatch struct {
	Name           *string
	Description    *string
	Status         *entproject.Status
	Priority       *entproject.Priority
	StartDate      *time.Time
	EndDate        *time.Time
	ClearStartDate bool
	ClearEndDate   bool
	ManagerID      *int
}

func (r *ProjectRepository) ListInTenant(ctx context.Context, tenantID int, f ProjectFilter, o ListOptions) ([]*ent.Project, int, error) {
	preds := []predicate.Project{entproject.TenantID(tenantID)}
	if o.Q != "" {
		preds = append(preds, entproject.NameContainsFold(o.Q))
	}
	if f.Status != nil {
		preds = append(preds, entproject.StatusEQ(*f.Status))
	}
	if f.VisibleTo != nil {
		uid := *f.VisibleTo
		preds = append(preds, entproject.Or(
			entproject.ManagerID(uid),
			entproject.HasMembersWith(entpm.UserID(uid)),
		))
	}

	total, err := r.client.Project.Query().Where(preds...).Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := r.client.Project.Query().
		Where(preds...).
		Order(orderBy(projectSortFields, o.Sort, entproject.FieldCreatedAt, o.Desc), ent.Asc(entproject.FieldID)).
		Limit(o.Limit).
		Offset(o.Offset).
		All(ctx)
	return items, total, err
}

func (r *ProjectRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.Project, error) {
	return r.client.Project.Query().Where(entproject.ID(id), entproject.TenantID(tenantID)).Only(ctx)
}

// NameExists reports whether this tenant already has a project with this name (ignoring case).
func (r *ProjectRepository) NameExists(ctx context.Context, tenantID int, name string) (bool, error) {
	return r.client.Project.Query().
		Where(entproject.TenantID(tenantID), entproject.NameEqualFold(name)).
		Exist(ctx)
}

func (r *ProjectRepository) Create(ctx context.Context, tenantID int, in ProjectInput) (*ent.Project, error) {
	c := r.client.Project.Create().
		SetTenantID(tenantID).
		SetName(in.Name).
		SetDescription(in.Description).
		SetNillableStartDate(in.StartDate).
		SetNillableEndDate(in.EndDate).
		SetManagerID(in.ManagerID)
	if in.Status != "" {
		c.SetStatus(in.Status)
	}
	if in.Priority != "" {
		c.SetPriority(in.Priority)
	}
	return c.Save(ctx)
}

func (r *ProjectRepository) Update(ctx context.Context, tenantID, id int, p ProjectPatch) (*ent.Project, error) {
	existing, err := r.GetInTenant(ctx, tenantID, id) // tenant check
	if err != nil {
		return nil, err
	}
	upd := r.client.Project.UpdateOneID(existing.ID).
		SetNillableName(p.Name).
		SetNillableDescription(p.Description).
		SetNillableStatus(p.Status).
		SetNillablePriority(p.Priority).
		SetNillableManagerID(p.ManagerID)
	if p.StartDate != nil {
		upd.SetStartDate(*p.StartDate)
	}
	if p.EndDate != nil {
		upd.SetEndDate(*p.EndDate)
	}
	if p.ClearStartDate {
		upd.ClearStartDate()
	}
	if p.ClearEndDate {
		upd.ClearEndDate()
	}
	return upd.Save(ctx)
}

// Delete returns how many rows were removed (0 means: not found in this tenant).
func (r *ProjectRepository) Delete(ctx context.Context, tenantID, id int) (int, error) {
	return r.client.Project.Delete().Where(entproject.ID(id), entproject.TenantID(tenantID)).Exec(ctx)
}

func (r *ProjectRepository) IsMember(ctx context.Context, tenantID, projectID, userID int) (bool, error) {
	return r.client.ProjectMember.Query().
		Where(entpm.TenantID(tenantID), entpm.ProjectID(projectID), entpm.UserID(userID)).
		Exist(ctx)
}

func (r *ProjectRepository) ListMembers(ctx context.Context, tenantID, projectID int) ([]*ent.ProjectMember, error) {
	return r.client.ProjectMember.Query().
		Where(entpm.TenantID(tenantID), entpm.ProjectID(projectID)).
		WithUser().
		Order(ent.Asc(entpm.FieldID)).
		All(ctx)
}

func (r *ProjectRepository) AddMember(ctx context.Context, tenantID, projectID, userID int) error {
	_, err := r.client.ProjectMember.Create().
		SetTenantID(tenantID).
		SetProjectID(projectID).
		SetUserID(userID).
		Save(ctx)
	return err
}

func (r *ProjectRepository) RemoveMember(ctx context.Context, tenantID, projectID, userID int) (int, error) {
	return r.client.ProjectMember.Delete().
		Where(entpm.TenantID(tenantID), entpm.ProjectID(projectID), entpm.UserID(userID)).
		Exec(ctx)
}
