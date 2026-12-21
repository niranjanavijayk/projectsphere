package repository

import (
	"context"
	"time"

	"projectsphere/ent"
	"projectsphere/ent/predicate"
	entproject "projectsphere/ent/project"
	enttask "projectsphere/ent/task"
)

type TaskRepository struct {
	client *ent.Client
}

func NewTaskRepository(client *ent.Client) *TaskRepository {
	return &TaskRepository{client: client}
}

var taskSortFields = map[string]string{
	"title":      enttask.FieldTitle,
	"status":     enttask.FieldStatus,
	"due_date":   enttask.FieldDueDate,
	"created_at": enttask.FieldCreatedAt,
	"updated_at": enttask.FieldUpdatedAt,
}

type TaskFilter struct {
	Status     *enttask.Status
	Priority   *enttask.Priority
	ProjectID  *int
	AssigneeID *int
	Overdue    bool
	// VisibleTo limits results to tasks assigned to this user or inside projects
	// this user manages. nil means "no limit" (Org Admin).
	VisibleTo *int
}

type TaskInput struct {
	ProjectID   int
	Title       string
	Description string
	Priority    enttask.Priority // empty = database default
	DueDate     *time.Time
	AssigneeID  *int
	CreatorID   int
}

type TaskPatch struct {
	Title        *string
	Description  *string
	Status       *enttask.Status
	Priority     *enttask.Priority
	DueDate      *time.Time
	ClearDueDate bool
	AssigneeID   *int
	Unassign     bool
}

// taskPredicates turns a filter into database conditions. The tenant condition is ALWAYS first.
func taskPredicates(tenantID int, f TaskFilter, q string) []predicate.Task {
	preds := []predicate.Task{enttask.TenantID(tenantID)}
	if q != "" {
		preds = append(preds, enttask.Or(enttask.TitleContainsFold(q), enttask.DescriptionContainsFold(q)))
	}
	if f.Status != nil {
		preds = append(preds, enttask.StatusEQ(*f.Status))
	}
	if f.Priority != nil {
		preds = append(preds, enttask.PriorityEQ(*f.Priority))
	}
	if f.ProjectID != nil {
		preds = append(preds, enttask.ProjectIDEQ(*f.ProjectID))
	}
	if f.AssigneeID != nil {
		preds = append(preds, enttask.AssigneeIDEQ(*f.AssigneeID))
	}
	if f.Overdue {
		preds = append(preds, enttask.DueDateLT(time.Now()), enttask.StatusNEQ(enttask.StatusDone))
	}
	if f.VisibleTo != nil {
		uid := *f.VisibleTo
		preds = append(preds, enttask.Or(
			enttask.AssigneeID(uid),
			enttask.HasProjectWith(entproject.ManagerID(uid)),
		))
	}
	return preds
}

// CountInTenant is used by the dashboard.
func (r *TaskRepository) CountInTenant(ctx context.Context, tenantID int, f TaskFilter) (int, error) {
	return r.client.Task.Query().Where(taskPredicates(tenantID, f, "")...).Count(ctx)
}

func (r *TaskRepository) ListInTenant(ctx context.Context, tenantID int, f TaskFilter, o ListOptions) ([]*ent.Task, int, error) {
	preds := taskPredicates(tenantID, f, o.Q)

	total, err := r.client.Task.Query().Where(preds...).Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	items, err := r.client.Task.Query().
		Where(preds...).
		Order(orderBy(taskSortFields, o.Sort, enttask.FieldCreatedAt, o.Desc), ent.Asc(enttask.FieldID)).
		Limit(o.Limit).
		Offset(o.Offset).
		All(ctx)
	return items, total, err
}

// GetInTenant also loads the task's project (Edges.Project) so services can check permissions.
func (r *TaskRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.Task, error) {
	return r.client.Task.Query().
		Where(enttask.ID(id), enttask.TenantID(tenantID)).
		WithProject().
		Only(ctx)
}

func (r *TaskRepository) Create(ctx context.Context, tenantID int, in TaskInput) (*ent.Task, error) {
	c := r.client.Task.Create().
		SetTenantID(tenantID).
		SetProjectID(in.ProjectID).
		SetTitle(in.Title).
		SetDescription(in.Description).
		SetNillableDueDate(in.DueDate).
		SetNillableAssigneeID(in.AssigneeID).
		SetCreatorID(in.CreatorID)
	if in.Priority != "" {
		c.SetPriority(in.Priority)
	}
	return c.Save(ctx)
}

func (r *TaskRepository) Update(ctx context.Context, tenantID, id int, p TaskPatch) (*ent.Task, error) {
	existing, err := r.GetInTenant(ctx, tenantID, id) // tenant check
	if err != nil {
		return nil, err
	}
	upd := r.client.Task.UpdateOneID(existing.ID).
		SetNillableTitle(p.Title).
		SetNillableDescription(p.Description).
		SetNillableStatus(p.Status).
		SetNillablePriority(p.Priority)
	if p.DueDate != nil {
		upd.SetDueDate(*p.DueDate)
	}
	if p.ClearDueDate {
		upd.ClearDueDate()
	}
	if p.AssigneeID != nil {
		upd.SetAssigneeID(*p.AssigneeID)
	}
	if p.Unassign {
		upd.ClearAssigneeID()
	}
	return upd.Save(ctx)
}

func (r *TaskRepository) Delete(ctx context.Context, tenantID, id int) (int, error) {
	return r.client.Task.Delete().Where(enttask.ID(id), enttask.TenantID(tenantID)).Exec(ctx)
}
