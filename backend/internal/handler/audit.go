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

// Data shape: audit handler
type AuditHandler struct {
	audit *service.AuditService
}

// Create a new audit handler
func NewAuditHandler(audit *service.AuditService) *AuditHandler {
	// Return the result
	return &AuditHandler{audit: audit}
}

// Audit filter from
func auditFilterFrom(c *gin.Context) (service.AuditListFilter, bool) {
	f := service.AuditListFilter{EntityType: c.Query("entity_type")} // Build f
	var ok bool

	// Check the condition
	if f.EntityID, ok = optionalIntQuery(c, "entity_id"); !ok {
		// Return the result
		return f, false
	}

	// Check the condition
	if f.ActorID, ok = optionalIntQuery(c, "actor_id"); !ok {
		// Return the result
		return f, false
	}

	// Return the result
	return f, true
}

// List: GET /audit-logs (Org Admin). Only this tenant's history.
func (h *AuditHandler) List(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	f, ok := auditFilterFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read page, search and sort
	p := parseList(c)

	// Call list and get results
	items, total, err := h.audit.List(c.Request.Context(), a, f, p.options())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toAuditLogResponse), p.Page, p.PageSize, total))
}

// Platform: GET /admin/activity (Super Admin). Platform actions only, never tenant data.
func (h *AuditHandler) Platform(c *gin.Context) {
	f, ok := auditFilterFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read page, search and sort
	p := parseList(c)

	// Call list platform and get results
	items, total, err := h.audit.ListPlatform(c.Request.Context(), f, p.options())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.NewPage(mapList(items, toAuditLogResponse), p.Page, p.PageSize, total))
}
