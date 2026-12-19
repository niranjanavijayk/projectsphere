package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/dto"
	"projectsphere/internal/service"
)

type AuditHandler struct {
	audit *service.AuditService
}

func NewAuditHandler(audit *service.AuditService) *AuditHandler {
	return &AuditHandler{audit: audit}
}

func auditFilterFrom(c *gin.Context) (service.AuditListFilter, bool) {
	f := service.AuditListFilter{EntityType: c.Query("entity_type")}
	var ok bool
	if f.EntityID, ok = optionalIntQuery(c, "entity_id"); !ok {
		return f, false
	}
	if f.ActorID, ok = optionalIntQuery(c, "actor_id"); !ok {
		return f, false
	}
	return f, true
}

// List: GET /audit-logs (Org Admin). Only this tenant's history.
func (h *AuditHandler) List(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	f, ok := auditFilterFrom(c)
	if !ok {
		return
	}
	p := parseList(c)
	items, total, err := h.audit.List(c.Request.Context(), a, f, p.options())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toAuditLogResponse), p.Page, p.PageSize, total))
}

// Platform: GET /admin/activity (Super Admin). Platform actions only, never tenant data.
func (h *AuditHandler) Platform(c *gin.Context) {
	f, ok := auditFilterFrom(c)
	if !ok {
		return
	}
	p := parseList(c)
	items, total, err := h.audit.ListPlatform(c.Request.Context(), f, p.options())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toAuditLogResponse), p.Page, p.PageSize, total))
}
