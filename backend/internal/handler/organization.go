package handler // Part of the "handler" package

// Imports
import (
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"
)

// Data shape: organization request
type organizationRequest struct {
	Name         string `json:"name" binding:"required,max=150"`                // JSON field "name"
	ContactName  string `json:"contact_name" binding:"max=150"`                 // JSON field "contact_name"
	ContactEmail string `json:"contact_email" binding:"required,email,max=254"` // JSON field "contact_email"
}

// HANDLER: Organization details
func (h *TenantHandler) Profile(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}

	// Call profile, get t
	t, err := h.tenants.Profile(c.Request.Context(), a)

	// Stop if something failed
	if err != nil {
		// Reply not found with JSON
		c.JSON(http.StatusNotFound, gin.H{"code": "NOT_FOUND", "message": "organization not found"})

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{"name": t.Name, "code": t.Code, "contact_name": t.ContactName, "contact_email": t.ContactEmail})
}

// HANDLER: Edit organization details
func (h *TenantHandler) UpdateProfile(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	var req organizationRequest
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply bad request with JSON
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid request"})

		// Stop here
		return
	}

	// Check the condition
	if _, err := h.tenants.UpdateProfile(c.Request.Context(), a, req.Name, req.ContactName, req.ContactEmail); err != nil {
		// Reply conflict with JSON
		c.JSON(http.StatusConflict, gin.H{"code": "CONFLICT", "message": "could not save; the name may already be in use"})

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}
