package handler // Part of the "handler" package

// Imports
import (
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/service"
)

// Data shape: support access handler
type SupportAccessHandler struct {
	support *service.SupportAccessService
}

// Create a new support access handler
func NewSupportAccessHandler(support *service.SupportAccessService) *SupportAccessHandler {
	// Return the result
	return &SupportAccessHandler{support: support}
}

// Data shape: grant support access body
type grantSupportAccessBody struct {
	// JSON field "expires_in_minutes"
	ExpiresInMinutes int    `json:"expires_in_minutes" binding:"required,min=1,max=1440"`
	Reason           string `json:"reason" binding:"omitempty,max=500"` // JSON field "reason"
}

// HANDLER: Allow temporary support access
func (h *SupportAccessHandler) Grant(c *gin.Context) {
	actor, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	var req grantSupportAccessBody
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "expiration must be between 1 and 1440 minutes")

		// Stop here
		return
	}

	// Call grant, get grant
	grant, err := h.support.Grant(c.Request.Context(), actor, req.Reason, req.ExpiresInMinutes)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{
		"active": true, "expires_at": grant.ExpiresAt, "reason": grant.Reason,
	})
}

// Status
func (h *SupportAccessHandler) Status(c *gin.Context) {
	actor, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call status, get status
	status, err := h.support.Status(c.Request.Context(), actor.TenantID)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, status)
}

// HANDLER: Cancel support access
func (h *SupportAccessHandler) Revoke(c *gin.Context) {
	actor, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call revoke, get revoked
	revoked, err := h.support.Revoke(c.Request.Context(), actor)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{"revoked": revoked})
}

// Admin status
func (h *SupportAccessHandler) AdminStatus(c *gin.Context) {
	// Read the ID from the URL
	tenantID, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call status, get status
	status, err := h.support.Status(c.Request.Context(), tenantID)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, status)
}

// Admin view
func (h *SupportAccessHandler) AdminView(c *gin.Context) {
	// Read the ID from the URL
	tenantID, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call view, get view
	view, err := h.support.View(c.Request.Context(), platformActorID(c), tenantID)

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{
		"tenant": gin.H{
			"id": view.Tenant.ID, "name": view.Tenant.Name, "code": view.Tenant.Code,
			"contact_name": view.Tenant.ContactName, "contact_email": view.Tenant.ContactEmail,
			"status": view.Tenant.Status.String(),
		},
		"user_count": view.UserCount, "project_count": view.ProjectCount, "task_count": view.TaskCount,
	})
}
