package handler // Part of the "handler" package

// Imports
import (
	"time"

	// Imports
	"projectsphere/ent"
	enttask "projectsphere/ent/task"
	"projectsphere/internal/dto"
)

// To user response
func toUserResponse(u *ent.User) dto.UserResponse {
	// Return the result
	return dto.UserResponse{
		ID:       u.ID,            // Fill in id
		Name:     u.Name,          // Fill in name
		Email:    u.Email,         // Fill in email
		Role:     u.Role.String(), // Fill in role
		TenantID: u.TenantID,      // Fill in tenant ID
		IsActive: u.IsActive,      // Fill in is active
	}
}

// To project response
func toProjectResponse(p *ent.Project) dto.ProjectResponse {
	// Return the result
	return dto.ProjectResponse{
		ID:          p.ID,                // Fill in id
		Name:        p.Name,              // Fill in name
		Description: p.Description,       // Fill in description
		Status:      p.Status.String(),   // Fill in status
		Priority:    p.Priority.String(), // Fill in priority
		StartDate:   p.StartDate,         // Fill in start date
		EndDate:     p.EndDate,           // Fill in end date
		ManagerID:   p.ManagerID,         // Fill in manager ID
		CreatedAt:   p.CreatedAt,         // Fill in created at
		UpdatedAt:   p.UpdatedAt,         // Fill in updated at
	}
}

// To task response
func toTaskResponse(t *ent.Task) dto.TaskResponse {
	// Keep a value in overdue
	overdue := t.DueDate != nil && t.DueDate.Before(time.Now()) && t.Status != enttask.StatusDone

	// Return the result
	return dto.TaskResponse{
		ID:          t.ID,                // Fill in id
		ProjectID:   t.ProjectID,         // Fill in project ID
		Title:       t.Title,             // Fill in title
		Description: t.Description,       // Fill in description
		Status:      t.Status.String(),   // Fill in status
		Priority:    t.Priority.String(), // Fill in priority
		DueDate:     t.DueDate,           // Fill in due date
		AssigneeID:  t.AssigneeID,        // Fill in assignee ID
		CreatorID:   t.CreatorID,         // Fill in creator ID
		Overdue:     overdue,             // Fill in overdue
		CreatedAt:   t.CreatedAt,         // Fill in created at
		UpdatedAt:   t.UpdatedAt,         // Fill in updated at
	}
}

// To member response
func toMemberResponse(m *ent.ProjectMember) dto.MemberResponse {
	// Build r
	r := dto.MemberResponse{UserID: m.UserID}

	// Check the condition
	if m.Edges.User != nil {
		// Set name
		r.Name = m.Edges.User.Name

		// Set email
		r.Email = m.Edges.User.Email

		// Set role
		r.Role = m.Edges.User.Role.String()
	}
	return r // Return the result
}

func mapList[S any, T any](items []S, fn func(S) T) []T {
	// Out comes from make
	out := make([]T, 0, len(items))

	// Repeat for each of items
	for _, item := range items {
		// Out comes from append
		out = append(out, fn(item))
	}
	return out // Return the result
}
