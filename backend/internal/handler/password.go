package handler // Part of the "handler" package

// Imports
import (
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/service"
)

// Data shape: password handler
type PasswordHandler struct{ passwords *service.PasswordService }

// Create a new password handler
func NewPasswordHandler(p *service.PasswordService) *PasswordHandler {
	// Return the result
	return &PasswordHandler{passwords: p}
}

// Reset user
func (h *PasswordHandler) ResetUser(c *gin.Context) {
	// Who is calling (from the token)
	a, ok := actorFrom(c)

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	var req struct {
		Password string `json:"password" binding:"required"` // JSON field "password"
	}
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "password is required")

		// Stop here
		return
	}

	// Run it and check for an error
	if err := h.passwords.ResetByOrgAdmin(c.Request.Context(), a, id, req.Password); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}

// Reset org admin
func (h *PasswordHandler) ResetOrgAdmin(c *gin.Context) {
	// Read the id from the URL
	id, ok := pathID(c, "id")

	// Stop if not valid
	if !ok {
		// Stop here
		return
	}
	var req struct {
		Email    string `json:"email" binding:"required,email"` // JSON field "email"
		Password string `json:"password" binding:"required"`    // JSON field "password"
	}
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "admin email and password are required")

		// Stop here
		return
	}

	// Run it and check for an error
	if err := h.passwords.ResetOrgAdmin(c.Request.Context(), platformActorID(c), id, req.Email, req.Password); err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 204: done, nothing to send
	c.Status(http.StatusNoContent)
}
