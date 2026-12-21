package dto

type ProjectStats struct {
	Total    int            `json:"total"`
	ByStatus map[string]int `json:"by_status"`
}

type TaskStats struct {
	Total    int            `json:"total"`
	Overdue  int            `json:"overdue"`
	ByStatus map[string]int `json:"by_status"`
}

// DashboardResponse is the tenant dashboard. Everything is counted only over what
// the caller may see: an Org Admin sees the whole tenant, others see their own work.
type DashboardResponse struct {
	Projects       ProjectStats       `json:"projects"`
	Tasks          TaskStats          `json:"tasks"`
	MyOpenTasks    int                `json:"my_open_tasks"`
	TotalUsers     *int               `json:"total_users,omitempty"`     // Org Admin only
	OverdueTasks   []TaskResponse     `json:"overdue_tasks"`             // up to 5, oldest due date first
	RecentActivity []AuditLogResponse `json:"recent_activity,omitempty"` // Org Admin only
}

// PlatformDashboardResponse is the Super Admin dashboard (no tenant business data).
type PlatformDashboardResponse struct {
	TotalTenants    int                `json:"total_tenants"`
	ActiveTenants   int                `json:"active_tenants"`
	InactiveTenants int                `json:"inactive_tenants"`
	RecentActivity  []AuditLogResponse `json:"recent_activity"`
}
