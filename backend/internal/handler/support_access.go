package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/service"
)

type SupportAccessHandler struct {
	support *service.SupportAccessService
}

func NewSupportAccessHandler(support *service.SupportAccessService) *SupportAccessHandler {
	return &SupportAccessHandler{support: support}
}

type grantSupportAccessBody struct {
	ExpiresInMinutes int    `json:"expires_in_minutes" binding:"required,min=1,max=1440"`
	Reason           string `json:"reason" binding:"omitempty,max=500"`
}

func (h *SupportAccessHandler) Grant(c *gin.Context) {
	actor, ok := actorFrom(c)
	if !ok {
		return
	}
	var req grantSupportAccessBody
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "expiration must be between 1 and 1440 minutes")
		return
	}
	grant, err := h.support.Grant(c.Request.Context(), actor, req.Reason, req.ExpiresInMinutes)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"active": true, "expires_at": grant.ExpiresAt, "reason": grant.Reason,
	})
}

func (h *SupportAccessHandler) Status(c *gin.Context) {
	actor, ok := actorFrom(c)
	if !ok {
		return
	}
	status, err := h.support.Status(c.Request.Context(), actor.TenantID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (h *SupportAccessHandler) Revoke(c *gin.Context) {
	actor, ok := actorFrom(c)
	if !ok {
		return
	}
	revoked, err := h.support.Revoke(c.Request.Context(), actor)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"revoked": revoked})
}

func (h *SupportAccessHandler) AdminStatus(c *gin.Context) {
	tenantID, ok := pathID(c, "id")
	if !ok {
		return
	}
	status, err := h.support.Status(c.Request.Context(), tenantID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, status)
}

func (h *SupportAccessHandler) AdminView(c *gin.Context) {
	tenantID, ok := pathID(c, "id")
	if !ok {
		return
	}
	view, err := h.support.View(c.Request.Context(), platformActorID(c), tenantID)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"tenant": gin.H{
			"id": view.Tenant.ID, "name": view.Tenant.Name, "code": view.Tenant.Code,
			"contact_name": view.Tenant.ContactName, "contact_email": view.Tenant.ContactEmail,
			"status": view.Tenant.Status.String(),
		},
		"user_count": view.UserCount, "project_count": view.ProjectCount, "task_count": view.TaskCount,
	})
}
