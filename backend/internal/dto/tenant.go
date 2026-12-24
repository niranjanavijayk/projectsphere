package dto // Part of the "dto" package

// Data shape: create tenant request
type CreateTenantRequest struct {
	Name        string `json:"name" binding:"required,max=150"`          // JSON field "name"
	Code        string `json:"code" binding:"required,max=50"`           // JSON field "code"
	ContactName string `json:"contact_name" binding:"omitempty,max=150"` // JSON field "contact_name"

	// JSON field "contact_email"
	ContactEmail string `json:"contact_email" binding:"required,email,max=254"`
	OrgAdminName string `json:"org_admin_name" binding:"required,max=150"` // JSON field "org_admin_name"

	// JSON field "org_admin_email"
	OrgAdminEmail string `json:"org_admin_email" binding:"required,email,max=254"`
	// JSON field "org_admin_password"
	OrgAdminPassword string `json:"org_admin_password" binding:"required,min=8,max=72"`
}

// Data shape: tenant response
type TenantResponse struct {
	ID           int    `json:"id"`                     // JSON field "id"
	Name         string `json:"name"`                   // JSON field "name"
	Code         string `json:"code"`                   // JSON field "code"
	ContactName  string `json:"contact_name,omitempty"` // JSON field "contact_name"
	ContactEmail string `json:"contact_email"`          // JSON field "contact_email"
	Status       string `json:"status"`                 // JSON field "status"
}
