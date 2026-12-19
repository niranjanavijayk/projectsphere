package dto

type CreateTenantRequest struct {
	Name             string `json:"name" binding:"required,max=150"`
	Code             string `json:"code" binding:"required,max=50"`
	ContactName      string `json:"contact_name" binding:"omitempty,max=150"`
	ContactEmail     string `json:"contact_email" binding:"required,email,max=254"`
	OrgAdminName     string `json:"org_admin_name" binding:"required,max=150"`
	OrgAdminEmail    string `json:"org_admin_email" binding:"required,email,max=254"`
	OrgAdminPassword string `json:"org_admin_password" binding:"required,min=8,max=72"`
}

type TenantResponse struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Code         string `json:"code"`
	ContactName  string `json:"contact_name,omitempty"`
	ContactEmail string `json:"contact_email"`
	Status       string `json:"status"`
}
