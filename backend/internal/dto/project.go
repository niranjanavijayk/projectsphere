package dto

import "time"

type CreateProjectRequest struct {
	Name        string     `json:"name" binding:"required,max=200"`
	Description string     `json:"description" binding:"omitempty,max=5000"`
	Status      string     `json:"status" binding:"omitempty,oneof=planning active on_hold completed archived"`
	Priority    string     `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
	// ManagerID is optional. A Project Manager is always the manager of their own
	// projects; an Org Admin may name another manager from the same tenant.
	ManagerID *int `json:"manager_id" binding:"omitempty,gt=0"`
}

type UpdateProjectRequest struct {
	Name           *string    `json:"name" binding:"omitempty,min=1,max=200"`
	Description    *string    `json:"description" binding:"omitempty,max=5000"`
	Status         *string    `json:"status" binding:"omitempty,oneof=planning active on_hold completed archived"`
	Priority       *string    `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	StartDate      *time.Time `json:"start_date"`
	EndDate        *time.Time `json:"end_date"`
	ClearStartDate bool       `json:"clear_start_date"`
	ClearEndDate   bool       `json:"clear_end_date"`
	ManagerID      *int       `json:"manager_id" binding:"omitempty,gt=0"`
}

type ProjectResponse struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	StartDate   *time.Time `json:"start_date,omitempty"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	ManagerID   int        `json:"manager_id"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type AddMemberRequest struct {
	UserID int `json:"user_id" binding:"required,gt=0"`
}

type MemberResponse struct {
	UserID int    `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}
