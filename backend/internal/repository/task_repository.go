package repository // Part of the "repository" package

// Imports
import (
	"context"
	"time"

	// Imports
	"projectsphere/ent"
	"projectsphere/ent/predicate"
	entproject "projectsphere/ent/project"
	enttask "projectsphere/ent/task"
)

// Data shape: task repository
type TaskRepository struct {
	client *ent.Client
}

// Create a new task repository
func NewTaskRepository(client *ent.Client) *TaskRepository {
	// Return the result
	return &TaskRepository{client: client}
}

// Only these sort names are allowed
var taskSortFields = map[string]string{
	"title":      enttask.FieldTitle,
	"status":     enttask.FieldStatus,
	"due_date":   enttask.FieldDueDate,
	"created_at": enttask.FieldCreatedAt,
	"updated_at": enttask.FieldUpdatedAt,
}

// Data shape: task filter
type TaskFilter struct {
	Status     *enttask.Status   // Field: status
	Priority   *enttask.Priority // Field: priority
	ProjectID  *int              // Field: project ID
	AssigneeID *int              // Field: assignee ID
	Overdue    bool              // Field: overdue
	// VisibleTo limits results to tasks assigned to this user or inside projects
	// this user manages. nil means "no limit" (Org Admin).
	VisibleTo *int // Field: visible to
}

// Data shape: task input
type TaskInput struct {
	ProjectID   int              // Field: project ID
	Title       string           // Field: title
	Description string           // Field: description
	Priority    enttask.Priority // empty = database default
	DueDate     *time.Time       // Field: due date
	AssigneeID  *int             // Field: assignee ID
	CreatorID   int              // Field: creator ID
}

// Data shape: task patch
type TaskPatch struct {
	Title        *string           // Field: title
	Description  *string           // Field: description
	Status       *enttask.Status   // Field: status
	Priority     *enttask.Priority // Field: priority
	DueDate      *time.Time        // Field: due date
	ClearDueDate bool              // Field: clear due date
	AssigneeID   *int              // Field: assignee ID
	Unassign     bool              // Field: unassign
}

// taskPredicates turns a filter into database conditions. The tenant condition is ALWAYS first.
func taskPredicates(tenantID int, f TaskFilter, q string) []predicate.Task {
	// Every task query filters by organization first
	preds := []predicate.Task{enttask.TenantID(tenantID)}

	// Check the condition
	if q != "" {
		// Preds comes from append
		preds = append(preds, enttask.Or(enttask.TitleContainsFold(q), enttask.DescriptionContainsFold(q)))
	}

	// Was status sent?
	if f.Status != nil {
		// Preds comes from append
		preds = append(preds, enttask.StatusEQ(*f.Status))
	}

	// Was priority sent?
	if f.Priority != nil {
		// Preds comes from append
		preds = append(preds, enttask.PriorityEQ(*f.Priority))
	}

	// Was project ID sent?
	if f.ProjectID != nil {
		// Preds comes from append
		preds = append(preds, enttask.ProjectIDEQ(*f.ProjectID))
	}

	// Was assignee ID sent?
	if f.AssigneeID != nil {
		// Preds comes from append
		preds = append(preds, enttask.AssigneeIDEQ(*f.AssigneeID))
	}

	// Check the condition
	if f.Overdue {
		// Preds comes from append
		preds = append(preds, enttask.DueDateLT(time.Now()), enttask.StatusNEQ(enttask.StatusDone))
	}

	// Was visible to sent?
	if f.VisibleTo != nil {
		// Keep a value in uid
		uid := *f.VisibleTo

		// Preds comes from append
		preds = append(preds, enttask.Or(
			enttask.AssigneeID(uid),
			enttask.HasProjectWith(entproject.ManagerID(uid)),
		))
	}
	return preds // Return the result
}

// CountInTenant is used by the dashboard.
func (r *TaskRepository) CountInTenant(ctx context.Context, tenantID int, f TaskFilter) (int, error) {
	// Return the result
	return r.client.Task.Query().Where(taskPredicates(tenantID, f, "")...).Count(ctx)
}

// Count, then fetch one page
func (r *TaskRepository) ListInTenant(ctx context.Context, tenantID int, f TaskFilter, o ListOptions) ([]*ent.Task, int, error) {
	// Preds comes from task predicates
	preds := taskPredicates(tenantID, f, o.Q)

	// Start a database query
	total, err := r.client.Task.Query().Where(preds...).Count(ctx)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Start a database query
	items, err := r.client.Task.Query().

		// Filter the rows (WHERE)
		Where(preds...).

		// Sort the rows
		Order(orderBy(taskSortFields, o.Sort, enttask.FieldCreatedAt, o.Desc), ent.Asc(enttask.FieldID)).

		// How many rows
		Limit(o.Limit).

		// How many to skip
		Offset(o.Offset).

		// Run it and get all rows
		All(ctx)

	// Return the result
	return items, total, err
}

// GetInTenant also loads the task's project (Edges.Project) so services can check permissions.
func (r *TaskRepository) GetInTenant(ctx context.Context, tenantID, id int) (*ent.Task, error) {
	// Return the result
	return r.client.Task.Query().

		// Filter the rows (WHERE)
		Where(enttask.ID(id), enttask.TenantID(tenantID)).
		WithProject().

		// Run it; expect exactly one
		Only(ctx)
}

// REPOSITORY: Add a new record
func (r *TaskRepository) Create(ctx context.Context, tenantID int, in TaskInput) (*ent.Task, error) {
	// Start building a new row
	c := r.client.Task.Create().

		// Set tenant ID
		SetTenantID(tenantID).

		// Set project ID
		SetProjectID(in.ProjectID).

		// Set title
		SetTitle(in.Title).

		// Set description
		SetDescription(in.Description).

		// Set nillable due date
		SetNillableDueDate(in.DueDate).

		// Set nillable assignee ID
		SetNillableAssigneeID(in.AssigneeID).

		// Set creator ID
		SetCreatorID(in.CreatorID)

	// Check the condition
	if in.Priority != "" {
		c.SetPriority(in.Priority)
	}

	// Return the result
	return c.Save(ctx)
}

// REPOSITORY: Change a record
func (r *TaskRepository) Update(ctx context.Context, tenantID, id int, p TaskPatch) (*ent.Task, error) {
	// Call get in tenant, get existing
	existing, err := r.GetInTenant(ctx, tenantID, id) // tenant check

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Upd comes from update one ID
	upd := r.client.Task.UpdateOneID(existing.ID).

		// Set nillable title
		SetNillableTitle(p.Title).

		// Set nillable description
		SetNillableDescription(p.Description).

		// Set nillable status
		SetNillableStatus(p.Status).

		// Set nillable priority
		SetNillablePriority(p.Priority)

	// Was due date sent?
	if p.DueDate != nil {
		upd.SetDueDate(*p.DueDate)
	}

	// Check the condition
	if p.ClearDueDate {
		upd.ClearDueDate()
	}

	// Was assignee ID sent?
	if p.AssigneeID != nil {
		upd.SetAssigneeID(*p.AssigneeID)
	}

	// Check the condition
	if p.Unassign {
		upd.ClearAssigneeID()
	}

	// Return the result
	return upd.Save(ctx)
}

// REPOSITORY: Remove a record
func (r *TaskRepository) Delete(ctx context.Context, tenantID, id int) (int, error) {
	// Return the result
	return r.client.Task.Delete().Where(enttask.ID(id), enttask.TenantID(tenantID)).Exec(ctx)
}
