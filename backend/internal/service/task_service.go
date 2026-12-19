package service

import (
	"context"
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
}

func NewTaskService(tasks *repository.TaskRepository, users *repository.UserRepository, projects *ProjectService) *TaskService {
	return &TaskService{tasks: tasks, users: users, projects: projects}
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
	return t, translate(err)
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
	return updated, translate(err)
}

func (s *TaskService) Delete(ctx context.Context, a Actor, id int) error {
	_, p, err := s.loadTask(ctx, a, id)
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
	return nil
}
