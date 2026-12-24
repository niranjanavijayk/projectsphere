package handler // Part of the "handler" package

// Imports
import (
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

// Data shape: dashboard handler
type DashboardHandler struct {
	dashboard *service.DashboardService
}

// Create a new dashboard handler
func NewDashboardHandler(dashboard *service.DashboardService) *DashboardHandler {
	// Return the result
	return &DashboardHandler{dashboard: dashboard}
}

// Tenant: GET /dashboard
func (h *DashboardHandler) Tenant(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call tenant, get st
	st, err := h.dashboard.Tenant(c.Request.Context(), a)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.DashboardResponse{
		// Fill in projects
		Projects: dto.ProjectStats{Total: st.ProjectsTotal, ByStatus: st.ProjectsByStatus},

		// Fill in tasks
		Tasks:          dto.TaskStats{Total: st.TasksTotal, Overdue: st.TasksOverdue, ByStatus: st.TasksByStatus},
		MyOpenTasks:    st.MyOpenTasks,                           // Fill in my open tasks
		TotalUsers:     st.TotalUsers,                            // Fill in total users
		OverdueTasks:   mapList(st.OverdueTasks, toTaskResponse), // Fill in overdue tasks
		RecentActivity: mapList(st.Recent, toAuditLogResponse),   // Fill in recent activity
	})
}

// Platform: GET /admin/dashboard (Super Admin)
func (h *DashboardHandler) Platform(c *gin.Context) {
	// Call platform, get st
	st, err := h.dashboard.Platform(c.Request.Context())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.PlatformDashboardResponse{
		TotalTenants:    st.TotalTenants,                        // Fill in total tenants
		ActiveTenants:   st.ActiveTenants,                       // Fill in active tenants
		InactiveTenants: st.InactiveTenants,                     // Fill in inactive tenants
		RecentActivity:  mapList(st.Recent, toAuditLogResponse), // Fill in recent activity
	})
}
