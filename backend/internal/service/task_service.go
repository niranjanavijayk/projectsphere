package service

import (
	"context"
	"fmt"
	"strings"

	"projectsphere/ent"
	enttask "projectsphere/ent/task"
	"projectsphere/internal/dto"
	"projectsphere/internal/repository"
)

type TaskService struct {
	tasks    *repository.TaskRepository
	users    *repository.UserRepository
	projects *ProjectService
	notify   *NotificationService
	audit    *AuditService
}

func NewTaskService(tasks *repository.TaskRepository, users *repository.UserRepository, projects *ProjectService, notify *NotificationService, audit *AuditService) *TaskService {
	return &TaskService{tasks: tasks, users: users, projects: projects, notify: notify, audit: audit}
}

type TaskListFilter struct {
	Status     string
	Priority   string
	ProjectID  *int
	AssigneeID *int
	Overdue    bool
}

// checkAssignee: the assignee must be an active user of this tenant who works on the project.
func (s *TaskService) checkAssignee(ctx context.Context, a Actor, p *ent.Project, assigneeID int) error {
	u, err := s.users.GetInTenant(ctx, a.TenantID, assigneeID)
	if err != nil {
		if ent.IsNotFound(err) {
			return invalid("assignee not found in your organization")
		}
		return translate(err)
	}
	if !u.IsActive {
		return invalid("assignee is not active")
	}
	if u.ID == p.ManagerID {
		return nil
	}
	member, err := s.projects.projects.IsMember(ctx, a.TenantID, p.ID, u.ID)
	if err != nil {
		return translate(err)
	}
	if !member {
		return invalid("assignee must be a member of the project")
	}
	return nil
}

func (s *TaskService) Create(ctx context.Context, a Actor, projectID int, req dto.CreateTaskRequest) (*ent.Task, error) {
	p, err := s.projects.load(ctx, a, projectID)
	if err != nil {
		return nil, err
	}
	if !canManage(a, p) {
		return nil, forbidden("only the project manager or an organization admin can create tasks")
	}
	if req.AssigneeID != nil {
		if err := s.checkAssignee(ctx, a, p, *req.AssigneeID); err != nil {
			return nil, err
		}
	}
	t, err := s.tasks.Create(ctx, a.TenantID, repository.TaskInput{
		ProjectID:   p.ID,
		Title:       strings.TrimSpace(req.Title),
		Description: req.Description,
		Priority:    enttask.Priority(req.Priority),
		DueDate:     req.DueDate,
		AssigneeID:  req.AssigneeID,
		CreatorID:   a.UserID,
	})
	if err != nil {
		return nil, translate(err)
	}
	s.audit.Record(ctx, a, "task.created", "task", t.ID, map[string]any{"title": t.Title, "project_id": p.ID})
	if t.AssigneeID != nil {
		s.notify.Notify(ctx, a, *t.AssigneeID, "task_assigned",
			fmt.Sprintf("You were assigned the task \"%s\"", t.Title), "task", t.ID)
	}
	return t, nil
}

func (s *TaskService) buildFilter(a Actor, f TaskListFilter) (repository.TaskFilter, error) {
	rf := repository.TaskFilter{ProjectID: f.ProjectID, AssigneeID: f.AssigneeID, Overdue: f.Overdue}
	if f.Status != "" {
		st := enttask.Status(f.Status)
		if enttask.StatusValidator(st) != nil {
			return rf, invalid("invalid status filter")
		}
		rf.Status = &st
	}
	if f.Priority != "" {
		pr := enttask.Priority(f.Priority)
		if enttask.PriorityValidator(pr) != nil {
			return rf, invalid("invalid priority filter")
		}
		rf.Priority = &pr
	}
	if !a.IsOrgAdmin() {
		uid := a.UserID
		rf.VisibleTo = &uid
	}
	return rf, nil
}

func (s *TaskService) list(ctx context.Context, a Actor, rf repository.TaskFilter, o ListOptions) ([]*ent.Task, int, error) {
	if o.Sort == "" {
		o.Sort, o.Desc = "created_at", true
	}
	items, total, err := s.tasks.ListInTenant(ctx, a.TenantID, rf, o)
	return items, total, translate(err)
}

// List returns every task the actor is allowed to see in their tenant.
func (s *TaskService) List(ctx context.Context, a Actor, f TaskListFilter, o ListOptions) ([]*ent.Task, int, error) {
	rf, err := s.buildFilter(a, f)
	if err != nil {
		return nil, 0, err
	}
	return s.list(ctx, a, rf, o)
}

// ListMine is "My Tasks": always the tasks assigned to the caller.
func (s *TaskService) ListMine(ctx context.Context, a Actor, f TaskListFilter, o ListOptions) ([]*ent.Task, int, error) {
	uid := a.UserID
	f.AssigneeID = &uid
	rf, err := s.buildFilter(a, f)
	if err != nil {
		return nil, 0, err
	}
	return s.list(ctx, a, rf, o)
}

func (s *TaskService) ListByProject(ctx context.Context, a Actor, projectID int, f TaskListFilter, o ListOptions) ([]*ent.Task, int, error) {
	if _, err := s.projects.load(ctx, a, projectID); err != nil {
		return nil, 0, err
	}
	f.ProjectID = &projectID
	rf, err := s.buildFilter(a, f)
	if err != nil {
		return nil, 0, err
	}
	return s.list(ctx, a, rf, o)
}

func isAssignee(a Actor, t *ent.Task) bool {
	return t.AssigneeID != nil && *t.AssigneeID == a.UserID
}

// loadTask returns the task only if the actor may see it, otherwise "not found".
func (s *TaskService) loadTask(ctx context.Context, a Actor, id int) (*ent.Task, *ent.Project, error) {
	t, err := s.tasks.GetInTenant(ctx, a.TenantID, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil, notFound("task not found")
		}
		return nil, nil, translate(err)
	}
	p := t.Edges.Project
	if p == nil {
		return nil, nil, notFound("task not found")
	}
	if a.IsOrgAdmin() || isAssignee(a, t) || p.ManagerID == a.UserID {
		return t, p, nil
	}
	return nil, nil, notFound("task not found")
}

func (s *TaskService) Get(ctx context.Context, a Actor, id int) (*ent.Task, error) {
	t, _, err := s.loadTask(ctx, a, id)
	return t, err
}

func (s *TaskService) Update(ctx context.Context, a Actor, id int, req dto.UpdateTaskRequest) (*ent.Task, error) {
	t, p, err := s.loadTask(ctx, a, id)
	if err != nil {
		return nil, err
	}
	manage := canManage(a, p)
	if !manage {
		// An assignee (a Team Member) may change ONLY the status.
		onlyStatus := req.Title == nil && req.Description == nil && req.Priority == nil &&
			req.DueDate == nil && !req.ClearDueDate && req.AssigneeID == nil && !req.Unassign
		if !isAssignee(a, t) || !onlyStatus {
			return nil, forbidden("you can only update the status of tasks assigned to you")
		}
	}
	if req.Unassign && req.AssigneeID != nil {
		return nil, invalid("send either assignee_id or unassign, not both")
	}
	if req.AssigneeID != nil {
		if err := s.checkAssignee(ctx, a, p, *req.AssigneeID); err != nil {
			return nil, err
		}
	}
	patch := repository.TaskPatch{
		Description:  req.Description,
		DueDate:      req.DueDate,
		ClearDueDate: req.ClearDueDate,
		AssigneeID:   req.AssigneeID,
		Unassign:     req.Unassign,
	}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, invalid("title cannot be empty")
		}
		patch.Title = &title
	}
	if req.Status != nil {
		st := enttask.Status(*req.Status)
		patch.Status = &st
	}
	if req.Priority != nil {
		pr := enttask.Priority(*req.Priority)
		patch.Priority = &pr
	}
	updated, err := s.tasks.Update(ctx, a.TenantID, id, patch)
	if err != nil {
		return nil, translate(err)
	}
	s.afterUpdate(ctx, a, t, p, updated, req)
	return updated, nil
}

// afterUpdate writes the audit line and sends notifications once the update succeeded.
func (s *TaskService) afterUpdate(ctx context.Context, a Actor, before *ent.Task, p *ent.Project, after *ent.Task, req dto.UpdateTaskRequest) {
	changed := []string{}
	add := func(isChanged bool, name string) {
		if isChanged {
			changed = append(changed, name)
		}
	}
	add(req.Title != nil, "title")
	add(req.Description != nil, "description")
	add(req.Status != nil, "status")
	add(req.Priority != nil, "priority")
	add(req.DueDate != nil || req.ClearDueDate, "due_date")
	add(req.AssigneeID != nil || req.Unassign, "assignee")

	details := map[string]any{"fields": changed}
	statusChanged := before.Status != after.Status
	if statusChanged {
		details["status_from"] = before.Status.String()
		details["status_to"] = after.Status.String()
	}
	s.audit.Record(ctx, a, "task.updated", "task", after.ID, details)

	// New assignee gets "you were assigned".
	if after.AssigneeID != nil && (before.AssigneeID == nil || *before.AssigneeID != *after.AssigneeID) {
		s.notify.Notify(ctx, a, *after.AssigneeID, "task_assigned",
			fmt.Sprintf("You were assigned the task \"%s\"", after.Title), "task", after.ID)
	}
	// Manager and assignee hear about status changes (never the person who made the change).
	if statusChanged {
		recipients := []int{p.ManagerID}
		if after.AssigneeID != nil {
			recipients = append(recipients, *after.AssigneeID)
		}
		s.notify.NotifyMany(ctx, a, recipients, "task_status_changed",
			fmt.Sprintf("Task \"%s\" moved to %s", after.Title, after.Status.String()), "task", after.ID)
	}
}

func (s *TaskService) Delete(ctx context.Context, a Actor, id int) error {
	t, p, err := s.loadTask(ctx, a, id)
	if err != nil {
		return err
	}
	if !canManage(a, p) {
		return forbidden("only the project manager or an organization admin can delete tasks")
	}
	n, err := s.tasks.Delete(ctx, a.TenantID, id)
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return notFound("task not found")
	}
	s.audit.Record(ctx, a, "task.deleted", "task", id, map[string]any{"title": t.Title})
	return nil
}
