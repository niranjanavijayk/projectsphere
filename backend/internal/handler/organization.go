package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type organizationRequest struct {
	Name         string `json:"name" binding:"required,max=150"`
	ContactName  string `json:"contact_name" binding:"max=150"`
	ContactEmail string `json:"contact_email" binding:"required,email,max=254"`
}

func (h *TenantHandler) Profile(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	t, err := h.tenants.Profile(c.Request.Context(), a)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": "NOT_FOUND", "message": "organization not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"name": t.Name, "code": t.Code, "contact_name": t.ContactName, "contact_email": t.ContactEmail})
}

func (h *TenantHandler) UpdateProfile(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	var req organizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid request"})
		return
	}
	if _, err := h.tenants.UpdateProfile(c.Request.Context(), a, req.Name, req.ContactName, req.ContactEmail); err != nil {
		c.JSON(http.StatusConflict, gin.H{"code": "CONFLICT", "message": "could not save; the name may already be in use"})
		return
	}
	c.Status(http.StatusNoContent)
}
