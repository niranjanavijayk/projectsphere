package dto // Part of the "dto" package

// Imports
import "time"

// Data shape: create project request
type CreateProjectRequest struct {
	Name        string `json:"name" binding:"required,max=200"`          // JSON field "name"
	Description string `json:"description" binding:"omitempty,max=5000"` // JSON field "description"

	// JSON field "status"
	Status string `json:"status" binding:"omitempty,oneof=planning active on_hold completed archived"`
	// JSON field "priority"
	Priority  string     `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	StartDate *time.Time `json:"start_date"` // JSON field "start_date"
	EndDate   *time.Time `json:"end_date"`   // JSON field "end_date"
	// ManagerID is optional. A Project Manager is always the manager of their own
	// projects; an Org Admin may name another manager from the same tenant.
	ManagerID *int `json:"manager_id" binding:"omitempty,gt=0"` // JSON field "manager_id"
}

// Data shape: update project request
type UpdateProjectRequest struct {
	Name        *string `json:"name" binding:"omitempty,min=1,max=200"`   // JSON field "name"
	Description *string `json:"description" binding:"omitempty,max=5000"` // JSON field "description"

	// JSON field "status"
	Status *string `json:"status" binding:"omitempty,oneof=planning active on_hold completed archived"`
	// JSON field "priority"
	Priority       *string    `json:"priority" binding:"omitempty,oneof=low medium high critical"`
	StartDate      *time.Time `json:"start_date"`                          // JSON field "start_date"
	EndDate        *time.Time `json:"end_date"`                            // JSON field "end_date"
	ClearStartDate bool       `json:"clear_start_date"`                    // JSON field "clear_start_date"
	ClearEndDate   bool       `json:"clear_end_date"`                      // JSON field "clear_end_date"
	ManagerID      *int       `json:"manager_id" binding:"omitempty,gt=0"` // JSON field "manager_id"
}

// Data shape: project response
type ProjectResponse struct {
	ID          int        `json:"id"`                   // JSON field "id"
	Name        string     `json:"name"`                 // JSON field "name"
	Description string     `json:"description"`          // JSON field "description"
	Status      string     `json:"status"`               // JSON field "status"
	Priority    string     `json:"priority"`             // JSON field "priority"
	StartDate   *time.Time `json:"start_date,omitempty"` // JSON field "start_date"
	EndDate     *time.Time `json:"end_date,omitempty"`   // JSON field "end_date"
	ManagerID   int        `json:"manager_id"`           // JSON field "manager_id"
	CreatedAt   time.Time  `json:"created_at"`           // JSON field "created_at"
	UpdatedAt   time.Time  `json:"updated_at"`           // JSON field "updated_at"
}

// Data shape: add member request
type AddMemberRequest struct {
	UserID int `json:"user_id" binding:"required,gt=0"` // JSON field "user_id"
}

// Data shape: member response
type MemberResponse struct {
	UserID int    `json:"user_id"` // JSON field "user_id"
	Name   string `json:"name"`    // JSON field "name"
	Email  string `json:"email"`   // JSON field "email"
	Role   string `json:"role"`    // JSON field "role"
}
