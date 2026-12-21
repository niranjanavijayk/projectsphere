package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

type DashboardHandler struct {
	dashboard *service.DashboardService
}

func NewDashboardHandler(dashboard *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboard: dashboard}
}

// Tenant: GET /dashboard
func (h *DashboardHandler) Tenant(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	st, err := h.dashboard.Tenant(c.Request.Context(), a)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.DashboardResponse{
		Projects:       dto.ProjectStats{Total: st.ProjectsTotal, ByStatus: st.ProjectsByStatus},
		Tasks:          dto.TaskStats{Total: st.TasksTotal, Overdue: st.TasksOverdue, ByStatus: st.TasksByStatus},
		MyOpenTasks:    st.MyOpenTasks,
		TotalUsers:     st.TotalUsers,
		OverdueTasks:   mapList(st.OverdueTasks, toTaskResponse),
		RecentActivity: mapList(st.Recent, toAuditLogResponse),
	})
}

// Platform: GET /admin/dashboard (Super Admin)
func (h *DashboardHandler) Platform(c *gin.Context) {
	st, err := h.dashboard.Platform(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.PlatformDashboardResponse{
		TotalTenants:    st.TotalTenants,
		ActiveTenants:   st.ActiveTenants,
		InactiveTenants: st.InactiveTenants,
		RecentActivity:  mapList(st.Recent, toAuditLogResponse),
	})
}
