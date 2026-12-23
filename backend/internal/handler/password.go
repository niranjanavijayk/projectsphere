package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/internal/service"
)

type PasswordHandler struct{ passwords *service.PasswordService }

func NewPasswordHandler(p *service.PasswordService) *PasswordHandler {
	return &PasswordHandler{passwords: p}
}

func (h *PasswordHandler) ResetUser(c *gin.Context) {
	a, ok := actorFrom(c)
	if !ok {
		return
	}
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "password is required")
		return
	}
	if err := h.passwords.ResetByOrgAdmin(c.Request.Context(), a, id, req.Password); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *PasswordHandler) ResetOrgAdmin(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "admin email and password are required")
		return
	}
	if err := h.passwords.ResetOrgAdmin(c.Request.Context(), platformActorID(c), id, req.Email, req.Password); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
