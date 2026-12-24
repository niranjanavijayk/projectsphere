package service // Part of the "service" package

// Imports
import (
	"context"
	"fmt"
	"strings"

	// Imports
	"projectsphere/ent"
	enttask "projectsphere/ent/task"
	"projectsphere/internal/dto"
	"projectsphere/internal/repository"
)

// Data shape: task service
type TaskService struct {
	tasks    *repository.TaskRepository
	users    *repository.UserRepository
	projects *ProjectService
	notify   *NotificationService
	audit    *AuditService
}

// Create a new task service
func NewTaskService(tasks *repository.TaskRepository, users *repository.UserRepository, projects *ProjectService, notify *NotificationService, audit *AuditService) *TaskService {
	// Return the result
	return &TaskService{tasks: tasks, users: users, projects: projects, notify: notify, audit: audit}
}

// Data shape: task list filter
type TaskListFilter struct {
	Status     string // Field: status
	Priority   string // Field: priority
	ProjectID  *int   // Field: project ID
	AssigneeID *int   // Field: assignee ID
	Overdue    bool   // Field: overdue
}

// checkAssignee: the assignee must be an active user of this tenant who works on the project.
// RULE: assignee must be active and work on the project
func (s *TaskService) checkAssignee(ctx context.Context, a Actor, p *ent.Project, assigneeID int) error {
	// Call get in tenant, get u
	u, err := s.users.GetInTenant(ctx, a.TenantID, assigneeID)

	// Stop if something failed
	if err != nil {
		// Check the condition
		if ent.IsNotFound(err) {
			// Stop with a "invalid" error
			return invalid("assignee not found in your organization")
		}

		// Return the result
		return translate(err)
	}

	// Check the condition
	if !u.IsActive {
		// Stop with a "invalid" error
		return invalid("assignee is not active")
	}

	// Check the condition
	if u.ID == p.ManagerID {
		return nil // Finished with no error
	}

	// Call is member, get member
	member, err := s.projects.projects.IsMember(ctx, a.TenantID, p.ID, u.ID)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if !member {
		// Stop with a "invalid" error
		return invalid("assignee must be a member of the project")
	}
	return nil // Finished with no error
}

// Create: check permission, save, audit, notify
func (s *TaskService) Create(ctx context.Context, a Actor, projectID int, req dto.CreateTaskRequest) (*ent.Task, error) {
	// Load it only if this user may see it
	p, err := s.projects.load(ctx, a, projectID)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}
	// Not the manager or admin: refuse
	if !canManage(a, p) {
		// Stop with a "forbidden" error
		return nil, forbidden("only the project manager or an organization admin can create tasks")
	}

	// Was assignee ID sent?
	if req.AssigneeID != nil {
		// Run it and check for an error
		if err := s.checkAssignee(ctx, a, p, *req.AssigneeID); err != nil {
			// Return the error to the caller
			return nil, err
		}
	}

	// Call create, get t
	t, err := s.tasks.Create(ctx, a.TenantID, repository.TaskInput{
		ProjectID:   p.ID,                           // Fill in project ID
		Title:       strings.TrimSpace(req.Title),   // Fill in title
		Description: req.Description,                // Fill in description
		Priority:    enttask.Priority(req.Priority), // Fill in priority
		DueDate:     req.DueDate,                    // Fill in due date
		AssigneeID:  req.AssigneeID,                 // Fill in assignee ID
		CreatorID:   a.UserID,                       // Fill in creator ID
	})

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "task.created", "task", t.ID, map[string]any{"title": t.Title, "project_id": p.ID})

	// Was assignee ID sent?
	if t.AssigneeID != nil {
		// Send an in-app notification
		s.notify.Notify(ctx, a, *t.AssigneeID, "task_assigned",
			fmt.Sprintf("You were assigned the task \"%s\"", t.Title), "task", t.ID)
	}

	// Return the result
	return t, nil
}

// Build filter
func (s *TaskService) buildFilter(a Actor, f TaskListFilter) (repository.TaskFilter, error) {
	// Build rf
	rf := repository.TaskFilter{ProjectID: f.ProjectID, AssigneeID: f.AssigneeID, Overdue: f.Overdue}

	// Check the condition
	if f.Status != "" {
		// St comes from status
		st := enttask.Status(f.Status)

		// Check the condition
		if enttask.StatusValidator(st) != nil {
			// Return the result
			return rf, invalid("invalid status filter")
		}

		// Set status
		rf.Status = &st
	}

	// Check the condition
	if f.Priority != "" {
		// Pr comes from priority
		pr := enttask.Priority(f.Priority)

		// Check the condition
		if enttask.PriorityValidator(pr) != nil {
			// Return the result
			return rf, invalid("invalid priority filter")
		}

		// Set priority
		rf.Priority = &pr
	}
	// Check: is the caller not an Organization Admin?
	if !a.IsOrgAdmin() {
		// Keep a value in uid
		uid := a.UserID

		// Set visible to
		rf.VisibleTo = &uid
	}

	// Return the result
	return rf, nil
}

// List
func (s *TaskService) list(ctx context.Context, a Actor, rf repository.TaskFilter, o ListOptions) ([]*ent.Task, int, error) {
	// Check the condition
	if o.Sort == "" {
		o.Sort, o.Desc = "created_at", true
	}

	// Call list in tenant and get results
	items, total, err := s.tasks.ListInTenant(ctx, a.TenantID, rf, o)

	// Return the result
	return items, total, translate(err)
}

// List returns every task the actor is allowed to see in their tenant.
func (s *TaskService) List(ctx context.Context, a Actor, f TaskListFilter, o ListOptions) ([]*ent.Task, int, error) {
	// Call build filter, get rf
	rf, err := s.buildFilter(a, f)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Return the result
	return s.list(ctx, a, rf, o)
}

// ListMine is "My Tasks": always the tasks assigned to the caller.
func (s *TaskService) ListMine(ctx context.Context, a Actor, f TaskListFilter, o ListOptions) ([]*ent.Task, int, error) {
	// Keep a value in uid
	uid := a.UserID

	// Set assignee ID
	f.AssigneeID = &uid

	// Call build filter, get rf
	rf, err := s.buildFilter(a, f)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Return the result
	return s.list(ctx, a, rf, o)
}

// List by project
func (s *TaskService) ListByProject(ctx context.Context, a Actor, projectID int, f TaskListFilter, o ListOptions) ([]*ent.Task, int, error) {
	// Load it only if this user may see it
	if _, err := s.projects.load(ctx, a, projectID); err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Set project ID
	f.ProjectID = &projectID

	// Call build filter, get rf
	rf, err := s.buildFilter(a, f)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, 0, err
	}

	// Return the result
	return s.list(ctx, a, rf, o)
}

// Is assignee
func isAssignee(a Actor, t *ent.Task) bool {
	// Return the result
	return t.AssigneeID != nil && *t.AssigneeID == a.UserID
}

// loadTask returns the task only if the actor may see it, otherwise "not found".
// Returns a task only if this user may see it
func (s *TaskService) loadTask(ctx context.Context, a Actor, id int) (*ent.Task, *ent.Project, error) {
	// Call get in tenant, get t
	t, err := s.tasks.GetInTenant(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Check the condition
		if ent.IsNotFound(err) {
			// Return the result
			return nil, nil, notFound("task not found")
		}

		// Return the result
		return nil, nil, translate(err)
	}

	// Keep a value in p
	p := t.Edges.Project

	// Check the condition
	if p == nil {
		// Return the result
		return nil, nil, notFound("task not found")
	}

	// Is an Organization Admin?
	if a.IsOrgAdmin() || isAssignee(a, t) || p.ManagerID == a.UserID {
		// Return the result
		return t, p, nil
	}

	// Return the result
	return nil, nil, notFound("task not found")
}

// SERVICE: Get one record
func (s *TaskService) Get(ctx context.Context, a Actor, id int) (*ent.Task, error) {
	// Call load task and get results
	t, _, err := s.loadTask(ctx, a, id)

	// Return the result
	return t, err
}

// Update: managers change anything, assignee only the status
func (s *TaskService) Update(ctx context.Context, a Actor, id int, req dto.UpdateTaskRequest) (*ent.Task, error) {
	// Call load task and get results
	t, p, err := s.loadTask(ctx, a, id)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Manage comes from can manage
	manage := canManage(a, p)

	// Check the condition
	if !manage {
		// An assignee (a Team Member) may change ONLY the status.
		// True when nothing except status was sent
		onlyStatus := req.Title == nil && req.Description == nil && req.Priority == nil &&
			req.DueDate == nil && !req.ClearDueDate && req.AssigneeID == nil && !req.Unassign

		// Check the condition
		if !isAssignee(a, t) || !onlyStatus {
			// Stop with a "forbidden" error
			return nil, forbidden("you can only update the status of tasks assigned to you")
		}
	}

	// Check the condition
	if req.Unassign && req.AssigneeID != nil {
		// Stop with a "invalid" error
		return nil, invalid("send either assignee_id or unassign, not both")
	}

	// Was assignee ID sent?
	if req.AssigneeID != nil {
		// Run it and check for an error
		if err := s.checkAssignee(ctx, a, p, *req.AssigneeID); err != nil {
			// Return the error to the caller
			return nil, err
		}
	}
	patch := repository.TaskPatch{ // Build patch
		Description:  req.Description,  // Fill in description
		DueDate:      req.DueDate,      // Fill in due date
		ClearDueDate: req.ClearDueDate, // Fill in clear due date
		AssigneeID:   req.AssigneeID,   // Fill in assignee ID
		Unassign:     req.Unassign,     // Fill in unassign
	}

	// Was title sent?
	if req.Title != nil {
		// Title comes from trim space
		title := strings.TrimSpace(*req.Title)

		// Check the condition
		if title == "" {
			// Stop with a "invalid" error
			return nil, invalid("title cannot be empty")
		}

		// Set title
		patch.Title = &title
	}

	// Was status sent?
	if req.Status != nil {
		// St comes from status
		st := enttask.Status(*req.Status)

		// Set status
		patch.Status = &st
	}

	// Was priority sent?
	if req.Priority != nil {
		// Pr comes from priority
		pr := enttask.Priority(*req.Priority)

		// Set priority
		patch.Priority = &pr
	}

	// Call update, get updated
	updated, err := s.tasks.Update(ctx, a.TenantID, id, patch)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}
	s.afterUpdate(ctx, a, t, p, updated, req)

	// Return the result
	return updated, nil
}

// afterUpdate writes the audit line and sends notifications once the update succeeded.
// Audit log and notifications after saving
func (s *TaskService) afterUpdate(ctx context.Context, a Actor, before *ent.Task, p *ent.Project, after *ent.Task, req dto.UpdateTaskRequest) {
	// Keep a value in changed
	changed := []string{}

	// Add comes from func
	add := func(isChanged bool, name string) {
		// Check the condition
		if isChanged {
			// Changed comes from append
			changed = append(changed, name)
		}
	}
	add(req.Title != nil, "title")
	add(req.Description != nil, "description")
	add(req.Status != nil, "status")
	add(req.Priority != nil, "priority")
	add(req.DueDate != nil || req.ClearDueDate, "due_date")
	add(req.AssigneeID != nil || req.Unassign, "assignee")

	// Keep a value in details
	details := map[string]any{"fields": changed}

	// Keep a value in status changed
	statusChanged := before.Status != after.Status

	// Check the condition
	if statusChanged {
		details["status_from"] = before.Status.String()
		details["status_to"] = after.Status.String()
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "task.updated", "task", after.ID, details)

	// New assignee gets "you were assigned".
	if after.AssigneeID != nil && (before.AssigneeID == nil || *before.AssigneeID != *after.AssigneeID) {
		// Send an in-app notification
		s.notify.Notify(ctx, a, *after.AssigneeID, "task_assigned",
			fmt.Sprintf("You were assigned the task \"%s\"", after.Title), "task", after.ID)
	}
	// Manager and assignee hear about status changes (never the person who made the change).
	if statusChanged {
		// Keep a value in recipients
		recipients := []int{p.ManagerID}

		// Was assignee ID sent?
		if after.AssigneeID != nil {
			// Recipients comes from append
			recipients = append(recipients, *after.AssigneeID)
		}
		// Send an in-app notification
		s.notify.NotifyMany(ctx, a, recipients, "task_status_changed",
			fmt.Sprintf("Task \"%s\" moved to %s", after.Title, after.Status.String()), "task", after.ID)
	}
}

// SERVICE: Remove a record
func (s *TaskService) Delete(ctx context.Context, a Actor, id int) error {
	// Call load task and get results
	t, p, err := s.loadTask(ctx, a, id)

	// Stop if something failed
	if err != nil {
		return err // Return the error to the caller
	}
	// Not the manager or admin: refuse
	if !canManage(a, p) {
		// Stop with a "forbidden" error
		return forbidden("only the project manager or an organization admin can delete tasks")
	}

	// Call delete, get n
	n, err := s.tasks.Delete(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if n == 0 {
		// Stop with a "not found" error
		return notFound("task not found")
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "task.deleted", "task", id, map[string]any{"title": t.Title})
	return nil // Finished with no error
}
