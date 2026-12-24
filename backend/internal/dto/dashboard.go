package dto // Part of the "dto" package

// Data shape: project stats
type ProjectStats struct {
	Total    int            `json:"total"`     // JSON field "total"
	ByStatus map[string]int `json:"by_status"` // JSON field "by_status"
}

// Data shape: task stats
type TaskStats struct {
	Total    int            `json:"total"`     // JSON field "total"
	Overdue  int            `json:"overdue"`   // JSON field "overdue"
	ByStatus map[string]int `json:"by_status"` // JSON field "by_status"
}

// DashboardResponse is the tenant dashboard. Everything is counted only over what
// the caller may see: an Org Admin sees the whole tenant, others see their own work.
type DashboardResponse struct {
	Projects     ProjectStats   `json:"projects"`              // JSON field "projects"
	Tasks        TaskStats      `json:"tasks"`                 // JSON field "tasks"
	MyOpenTasks  int            `json:"my_open_tasks"`         // JSON field "my_open_tasks"
	TotalUsers   *int           `json:"total_users,omitempty"` // Org Admin only
	OverdueTasks []TaskResponse `json:"overdue_tasks"`         // up to 5, oldest due date first

	// JSON field "recent_activity"
	RecentActivity []AuditLogResponse `json:"recent_activity,omitempty"` // Org Admin only
}

// PlatformDashboardResponse is the Super Admin dashboard (no tenant business data).
type PlatformDashboardResponse struct {
	TotalTenants    int                `json:"total_tenants"`    // JSON field "total_tenants"
	ActiveTenants   int                `json:"active_tenants"`   // JSON field "active_tenants"
	InactiveTenants int                `json:"inactive_tenants"` // JSON field "inactive_tenants"
	RecentActivity  []AuditLogResponse `json:"recent_activity"`  // JSON field "recent_activity"
}
