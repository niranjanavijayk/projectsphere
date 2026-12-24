package service // Part of the "service" package

// Imports
import (
	"context"

	// Imports
	"projectsphere/ent"
	entproject "projectsphere/ent/project"
	enttask "projectsphere/ent/task"
	enttenant "projectsphere/ent/tenant"
	"projectsphere/internal/repository"
)

// Data shape: dashboard service
type DashboardService struct {
	tasks    *repository.TaskRepository
	projects *repository.ProjectRepository
	users    *repository.UserRepository
	tenants  *repository.TenantRepository
	audit    *AuditService
}

// Create a new dashboard service
func NewDashboardService(tasks *repository.TaskRepository, projects *repository.ProjectRepository, users *repository.UserRepository, tenants *repository.TenantRepository, audit *AuditService) *DashboardService {
	// Return the result
	return &DashboardService{tasks: tasks, projects: projects, users: users, tenants: tenants, audit: audit}
}

var (
	taskStatuses = []string{"todo", "in_progress", "in_review", "done"}

	// Keep a value in project statuses
	projectStatuses = []string{"planning", "active", "on_hold", "completed", "archived"}
)

// TenantStats holds plain numbers and rows; the handler turns them into JSON.
type TenantStats struct {
	ProjectsTotal    int            // Field: projects total
	ProjectsByStatus map[string]int // Field: projects by status
	TasksTotal       int            // Field: tasks total
	TasksOverdue     int            // Field: tasks overdue
	TasksByStatus    map[string]int // Field: tasks by status
	MyOpenTasks      int            // Field: my open tasks
	TotalUsers       *int           // Org Admin only
	OverdueTasks     []*ent.Task
	Recent           []*ent.AuditLog // Org Admin only
}

// Tenant counts only what the actor may see. An Org Admin sees the whole tenant;
// everybody else sees only their own projects and tasks.
func (s *DashboardService) Tenant(ctx context.Context, a Actor) (*TenantStats, error) {
	var visible *int
	// Check: is the caller not an Organization Admin?
	if !a.IsOrgAdmin() {
		// Keep a value in uid
		uid := a.UserID

		// Keep a value in visible
		visible = &uid
	}

	// Build st
	st := &TenantStats{ProjectsByStatus: map[string]int{}, TasksByStatus: map[string]int{}}

	// Repeat for each of project statuses
	for _, name := range projectStatuses {
		// Status comes from status
		status := entproject.Status(name)

		// Call list in tenant and get results
		_, total, err := s.projects.ListInTenant(ctx, a.TenantID, repository.ProjectFilter{Status: &status, VisibleTo: visible}, repository.ListOptions{Limit: 1})

		// Stop if something failed
		if err != nil {
			// Turn a database error into an app error
			return nil, translate(err)
		}

		// Set projects by status
		st.ProjectsByStatus[name] = total

		// Add to the total
		st.ProjectsTotal += total
	}

	// Repeat for each of task statuses
	for _, name := range taskStatuses {
		// Status comes from status
		status := enttask.Status(name)

		// Call count in tenant, get n
		n, err := s.tasks.CountInTenant(ctx, a.TenantID, repository.TaskFilter{Status: &status, VisibleTo: visible})

		// Stop if something failed
		if err != nil {
			// Turn a database error into an app error
			return nil, translate(err)
		}

		// Set tasks by status
		st.TasksByStatus[name] = n

		// Add to the total
		st.TasksTotal += n
	}

	overdue := repository.TaskFilter{Overdue: true, VisibleTo: visible} // Build overdue

	// Call count in tenant, get n
	n, err := s.tasks.CountInTenant(ctx, a.TenantID, overdue)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Set tasks overdue
	st.TasksOverdue = n
	st.OverdueTasks, _, err = s.tasks.ListInTenant(ctx, a.TenantID, overdue, repository.ListOptions{Sort: "due_date", Limit: 5})

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// my open tasks = assigned to me and not done
	uid := a.UserID

	// Call count in tenant, get mine
	mine, err := s.tasks.CountInTenant(ctx, a.TenantID, repository.TaskFilter{AssigneeID: &uid})

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Done comes from status
	done := enttask.Status("done")

	// Call count in tenant, get mine done
	mineDone, err := s.tasks.CountInTenant(ctx, a.TenantID, repository.TaskFilter{AssigneeID: &uid, Status: &done})

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Set my open tasks
	st.MyOpenTasks = mine - mineDone

	// Is an Organization Admin?
	if a.IsOrgAdmin() {
		// Call list in tenant and get results
		_, total, err := s.users.ListInTenant(ctx, a.TenantID, repository.UserFilter{}, repository.ListOptions{Limit: 1})

		// Stop if something failed
		if err != nil {
			// Turn a database error into an app error
			return nil, translate(err)
		}

		// Set total users
		st.TotalUsers = &total
		st.Recent, err = s.audit.Recent(ctx, a, 10)

		// Stop if something failed
		if err != nil {
			// Return the error to the caller
			return nil, err
		}
	}

	// Return the result
	return st, nil
}

// Data shape: platform stats
type PlatformStats struct {
	TotalTenants    int // Field: total tenants
	ActiveTenants   int // Field: active tenants
	InactiveTenants int // Field: inactive tenants
	Recent          []*ent.AuditLog
}

// Platform is the Super Admin dashboard: tenant numbers only, never tenant business data.
func (s *DashboardService) Platform(ctx context.Context) (*PlatformStats, error) {
	// Call count all, get total
	total, err := s.tenants.CountAll(ctx)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Call count by status, get active
	active, err := s.tenants.CountByStatus(ctx, enttenant.StatusActive)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Call count by status, get inactive
	inactive, err := s.tenants.CountByStatus(ctx, enttenant.StatusInactive)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Call list platform and get results
	recent, _, err := s.audit.ListPlatform(ctx, AuditListFilter{}, ListOptions{Limit: 10})

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Return the result
	return &PlatformStats{TotalTenants: total, ActiveTenants: active, InactiveTenants: inactive, Recent: recent}, nil
}
