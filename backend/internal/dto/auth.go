package dto // Part of the "dto" package

// Data shape: login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"` // JSON field "email"
	Password string `json:"password" binding:"required"`    // JSON field "password"
}

// Data shape: login response
type LoginResponse struct {
	Token string `json:"token"` // JSON field "token"
}

// Data shape: user response
type UserResponse struct {
	ID       int    `json:"id"`                  // JSON field "id"
	Name     string `json:"name"`                // JSON field "name"
	Email    string `json:"email"`               // JSON field "email"
	Role     string `json:"role"`                // JSON field "role"
	TenantID *int   `json:"tenant_id,omitempty"` // JSON field "tenant_id"
	IsActive bool   `json:"is_active"`           // JSON field "is_active"
}
