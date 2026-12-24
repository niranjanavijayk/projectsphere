package handler // Request receivers live here

// Imports
import (
	"errors"
	"net/http"

	// Imports
	"github.com/gin-gonic/gin"

	// Imports
	"projectsphere/ent"
	"projectsphere/internal/dto"
	"projectsphere/internal/middleware"
	"projectsphere/internal/service"
)

// Login request receiver
type AuthHandler struct {
	auth *service.AuthService // The service it uses
}

// Creates the handler
func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	// Store the service inside it
	return &AuthHandler{auth: auth}
}

// HANDLER: Sign in
func (h *AuthHandler) Login(c *gin.Context) {
	// Empty struct to hold the request body
	var req dto.LoginRequest
	// Read and validate the JSON body
	if err := c.ShouldBindJSON(&req); err != nil {
		// 400 bad request
		c.JSON(http.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "invalid request"})

		// Stop
		return
	}
	// Business logic is in the service
	result, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)

	// Wrong email or password?
	if errors.Is(err, service.ErrInvalidCredentials) {
		// 401 with one general message
		c.JSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "invalid email or password"})

		// Stop
		return
	}

	// Any other error?
	if err != nil {
		// 500 server error
		c.JSON(http.StatusInternalServerError, gin.H{"code": "INTERNAL_ERROR", "message": "login failed"})

		// Stop
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.LoginResponse{Token: result.Token})
}

// HANDLER: Current user
func (h *AuthHandler) Me(c *gin.Context) {
	// Read the data saved from the token
	claims, ok := middleware.Claims(c)

	// None found?
	if !ok {
		// 401
		c.Status(http.StatusUnauthorized)

		// Stop here
		return
	}

	// Load the user
	user, err := h.auth.Me(c.Request.Context(), claims.UserID)

	// Failed?
	if err != nil {
		// 401
		c.JSON(http.StatusUnauthorized, gin.H{"code": "UNAUTHORIZED", "message": "user not found"})

		// Stop here
		return
	}

	// Check it really is a user record
	entUser, ok := user.(*ent.User)

	// If not
	if !ok {
		// 500
		c.Status(http.StatusInternalServerError)

		// Stop here
		return
	}
	// 200: send the result
	c.JSON(http.StatusOK, dto.UserResponse{
		ID:       entUser.ID,            // User id
		Name:     entUser.Name,          // Name
		Email:    entUser.Email,         // Email
		Role:     entUser.Role.String(), // Role
		TenantID: entUser.TenantID,      // Organization id
		IsActive: entUser.IsActive,      // Active or not
	})
}
