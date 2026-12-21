package service

import (
	"context"

	"projectsphere/ent"
	entproject "projectsphere/ent/project"
	enttask "projectsphere/ent/task"
	enttenant "projectsphere/ent/tenant"
	"projectsphere/internal/repository"
)

type DashboardService struct {
	tasks    *repository.TaskRepository
	projects *repository.ProjectRepository
	users    *repository.UserRepository
	tenants  *repository.TenantRepository
	audit    *AuditService
}

func NewDashboardService(tasks *repository.TaskRepository, projects *repository.ProjectRepository, users *repository.UserRepository, tenants *repository.TenantRepository, audit *AuditService) *DashboardService {
	return &DashboardService{tasks: tasks, projects: projects, users: users, tenants: tenants, audit: audit}
}

var (
	taskStatuses    = []string{"todo", "in_progress", "in_review", "done"}
	projectStatuses = []string{"planning", "active", "on_hold", "completed", "archived"}
)

// TenantStats holds plain numbers and rows; the handler turns them into JSON.
type TenantStats struct {
	ProjectsTotal    int
	ProjectsByStatus map[string]int
	TasksTotal       int
	TasksOverdue     int
	TasksByStatus    map[string]int
	MyOpenTasks      int
	TotalUsers       *int // Org Admin only
	OverdueTasks     []*ent.Task
	Recent           []*ent.AuditLog // Org Admin only
}

// Tenant counts only what the actor may see. An Org Admin sees the whole tenant;
// everybody else sees only their own projects and tasks.
func (s *DashboardService) Tenant(ctx context.Context, a Actor) (*TenantStats, error) {
	var visible *int
	if !a.IsOrgAdmin() {
		uid := a.UserID
		visible = &uid
	}
	st := &TenantStats{ProjectsByStatus: map[string]int{}, TasksByStatus: map[string]int{}}

	for _, name := range projectStatuses {
		status := entproject.Status(name)
		_, total, err := s.projects.ListInTenant(ctx, a.TenantID, repository.ProjectFilter{Status: &status, VisibleTo: visible}, repository.ListOptions{Limit: 1})
		if err != nil {
			return nil, translate(err)
		}
		st.ProjectsByStatus[name] = total
		st.ProjectsTotal += total
	}

	for _, name := range taskStatuses {
		status := enttask.Status(name)
		n, err := s.tasks.CountInTenant(ctx, a.TenantID, repository.TaskFilter{Status: &status, VisibleTo: visible})
		if err != nil {
			return nil, translate(err)
		}
		st.TasksByStatus[name] = n
		st.TasksTotal += n
	}

	overdue := repository.TaskFilter{Overdue: true, VisibleTo: visible}
	n, err := s.tasks.CountInTenant(ctx, a.TenantID, overdue)
	if err != nil {
		return nil, translate(err)
	}
	st.TasksOverdue = n
	st.OverdueTasks, _, err = s.tasks.ListInTenant(ctx, a.TenantID, overdue, repository.ListOptions{Sort: "due_date", Limit: 5})
	if err != nil {
		return nil, translate(err)
	}

	// my open tasks = assigned to me and not done
	uid := a.UserID
	mine, err := s.tasks.CountInTenant(ctx, a.TenantID, repository.TaskFilter{AssigneeID: &uid})
	if err != nil {
		return nil, translate(err)
	}
	done := enttask.Status("done")
	mineDone, err := s.tasks.CountInTenant(ctx, a.TenantID, repository.TaskFilter{AssigneeID: &uid, Status: &done})
	if err != nil {
		return nil, translate(err)
	}
	st.MyOpenTasks = mine - mineDone

	if a.IsOrgAdmin() {
		_, total, err := s.users.ListInTenant(ctx, a.TenantID, repository.UserFilter{}, repository.ListOptions{Limit: 1})
		if err != nil {
			return nil, translate(err)
		}
		st.TotalUsers = &total
		st.Recent, err = s.audit.Recent(ctx, a, 10)
		if err != nil {
			return nil, err
		}
	}
	return st, nil
}

type PlatformStats struct {
	TotalTenants    int
	ActiveTenants   int
	InactiveTenants int
	Recent          []*ent.AuditLog
}

// Platform is the Super Admin dashboard: tenant numbers only, never tenant business data.
func (s *DashboardService) Platform(ctx context.Context) (*PlatformStats, error) {
	total, err := s.tenants.CountAll(ctx)
	if err != nil {
		return nil, translate(err)
	}
	active, err := s.tenants.CountByStatus(ctx, enttenant.StatusActive)
	if err != nil {
		return nil, translate(err)
	}
	inactive, err := s.tenants.CountByStatus(ctx, enttenant.StatusInactive)
	if err != nil {
		return nil, translate(err)
	}
	recent, _, err := s.audit.ListPlatform(ctx, AuditListFilter{}, ListOptions{Limit: 10})
	if err != nil {
		return nil, err
	}
	return &PlatformStats{TotalTenants: total, ActiveTenants: active, InactiveTenants: inactive, Recent: recent}, nil
}
