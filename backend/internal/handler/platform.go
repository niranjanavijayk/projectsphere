package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/service"
)

type PlatformHandler struct{ platform *service.PlatformService }

func NewPlatformHandler(platform *service.PlatformService) *PlatformHandler {
	return &PlatformHandler{platform: platform}
}

type platformSettingsBody struct {
	SupportEmail          string `json:"support_email" binding:"omitempty,email,max=254"`
	AllowNewOrganizations *bool  `json:"allow_new_organizations" binding:"required"`
}

func (h *PlatformHandler) Get(c *gin.Context) {
	current, err := h.platform.Get(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"support_email": current.SupportEmail, "allow_new_organizations": current.AllowNewOrganizations})
}

func (h *PlatformHandler) Update(c *gin.Context) {
	var req platformSettingsBody
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "enter a valid support email and registration choice")
		return
	}
	err := h.platform.Update(c.Request.Context(), platformActorID(c), service.PlatformSettings{
		SupportEmail: req.SupportEmail, AllowNewOrganizations: *req.AllowNewOrganizations,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	h.Get(c)
}

// RegistrationOpen stops organization creation while registration is turned off.
func (h *PlatformHandler) RegistrationOpen(c *gin.Context) {
	if err := h.platform.RequireRegistrationOpen(c.Request.Context()); err != nil {
		respondError(c, err)
		c.Abort()
		return
	}
	c.Next()
}
