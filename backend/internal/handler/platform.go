package handler // Part of the "handler" package

// Imports
import (
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/internal/service"
)

// Data shape: platform handler
type PlatformHandler struct{ platform *service.PlatformService }

// Create a new platform handler
func NewPlatformHandler(platform *service.PlatformService) *PlatformHandler {
	// Return the result
	return &PlatformHandler{platform: platform}
}

// Data shape: platform settings body
type platformSettingsBody struct {
	// JSON field "support_email"
	SupportEmail string `json:"support_email" binding:"omitempty,email,max=254"`
	// JSON field "allow_new_organizations"
	AllowNewOrganizations *bool `json:"allow_new_organizations" binding:"required"`
}

// HANDLER: Get one record
func (h *PlatformHandler) Get(c *gin.Context) {
	// Call get, get current
	current, err := h.platform.Get(c.Request.Context())

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, gin.H{"support_email": current.SupportEmail, "allow_new_organizations": current.AllowNewOrganizations})
}

// HANDLER: Change a record
func (h *PlatformHandler) Update(c *gin.Context) {
	var req platformSettingsBody
	// Fill it from JSON and check the rules; 400 if invalid
	if err := c.ShouldBindJSON(&req); err != nil {
		// Reply 400 bad request
		badRequest(c, "enter a valid support email and registration choice")

		// Stop here
		return
	}

	// Err comes from update
	err := h.platform.Update(c.Request.Context(), platformActorID(c), service.PlatformSettings{
		// Fill in support email
		SupportEmail: req.SupportEmail, AllowNewOrganizations: *req.AllowNewOrganizations,
	})

	// Stop if something failed
	if err != nil {
		// Send the matching error status
		respondError(c, err)

		// Stop here
		return
	}
	h.Get(c)
}

// RegistrationOpen stops organization creation while registration is turned off.
func (h *PlatformHandler) RegistrationOpen(c *gin.Context) {
	// Run it and check for an error
	if err := h.platform.RequireRegistrationOpen(c.Request.Context()); err != nil {
		// Send the matching error status
		respondError(c, err)
		c.Abort()

		// Stop here
		return
	}
	c.Next()
}
