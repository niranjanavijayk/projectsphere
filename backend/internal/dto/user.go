package dto // Part of the "dto" package

// CreateUserRequest is used by an Org Admin to add an employee to their own tenant.
// There is no tenant field on purpose: the tenant always comes from the JWT.
type CreateUserRequest struct {
	Name     string `json:"name" binding:"required,max=150"`          // JSON field "name"
	Email    string `json:"email" binding:"required,email,max=254"`   // JSON field "email"
	Password string `json:"password" binding:"required,min=8,max=72"` // JSON field "password"

	// JSON field "role"
	Role string `json:"role" binding:"required,oneof=org_admin project_manager team_member"`
}

// UpdateUserRequest changes only the fields that are sent (nil = leave as is).
type UpdateUserRequest struct {
	Name *string `json:"name" binding:"omitempty,min=1,max=150"` // JSON field "name"

	// JSON field "role"
	Role     *string `json:"role" binding:"omitempty,oneof=org_admin project_manager team_member"`
	IsActive *bool   `json:"is_active"` // JSON field "is_active"
}
