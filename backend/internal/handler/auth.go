package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"projectsphere/ent"
	"projectsphere/internal/dto"
	"projectsphere/internal/middleware"
	"projectsphere/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid request"})
		return
	}
	result, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "invalid email or password"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL_ERROR", "message": "login failed"})
		return
	}
	c.JSON(http.StatusOK, dto.LoginResponse{Token: result.Token})
}

func (h *AuthHandler) Me(c *gin.Context) {
	claims, ok := middleware.Claims(c)
	if !ok {
		c.Status(http.StatusUnauthorized)
		return
	}
	user, err := h.auth.Me(c.Request.Context(), claims.UserID)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "user not found"})
		return
	}
	entUser, ok := user.(*ent.User)
	if !ok {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, dto.UserResponse{
		ID:       entUser.ID,
		Name:     entUser.Name,
		Email:    entUser.Email,
		Role:     entUser.Role.String(),
		TenantID: entUser.TenantID,
		IsActive: entUser.IsActive,
	})
}
