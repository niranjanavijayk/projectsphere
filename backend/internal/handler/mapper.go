package handler

import (
	"time"

	"projectsphere/ent"
	enttask "projectsphere/ent/task"
	"projectsphere/internal/dto"
)

func toUserResponse(u *ent.User) dto.UserResponse {
	return dto.UserResponse{
		ID:       u.ID,
		Name:     u.Name,
		Email:    u.Email,
		Role:     u.Role.String(),
		TenantID: u.TenantID,
		IsActive: u.IsActive,
	}
}

func toProjectResponse(p *ent.Project) dto.ProjectResponse {
	return dto.ProjectResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Status:      p.Status.String(),
		Priority:    p.Priority.String(),
		StartDate:   p.StartDate,
		EndDate:     p.EndDate,
		ManagerID:   p.ManagerID,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func toTaskResponse(t *ent.Task) dto.TaskResponse {
	overdue := t.DueDate != nil && t.DueDate.Before(time.Now()) && t.Status != enttask.StatusDone
	return dto.TaskResponse{
		ID:          t.ID,
		ProjectID:   t.ProjectID,
		Title:       t.Title,
		Description: t.Description,
		Status:      t.Status.String(),
		Priority:    t.Priority.String(),
		DueDate:     t.DueDate,
		AssigneeID:  t.AssigneeID,
		CreatorID:   t.CreatorID,
		Overdue:     overdue,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func toMemberResponse(m *ent.ProjectMember) dto.MemberResponse {
	r := dto.MemberResponse{UserID: m.UserID}
	if m.Edges.User != nil {
		r.Name = m.Edges.User.Name
		r.Email = m.Edges.User.Email
		r.Role = m.Edges.User.Role.String()
	}
	return r
}

func mapList[S any, T any](items []S, fn func(S) T) []T {
	out := make([]T, 0, len(items))
	for _, item := range items {
		out = append(out, fn(item))
	}
	return out
}
