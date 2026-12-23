package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"projectsphere/ent"
	entproject "projectsphere/ent/project"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/dto"
	"projectsphere/internal/repository"
)

type ProjectService struct {
	projects *repository.ProjectRepository
	users    *repository.UserRepository
	notify   *NotificationService
	audit    *AuditService
}

func NewProjectService(projects *repository.ProjectRepository, users *repository.UserRepository, notify *NotificationService, audit *AuditService) *ProjectService {
	return &ProjectService{projects: projects, users: users, notify: notify, audit: audit}
}

// canManage: Org Admins manage every project of their tenant,
// Project Managers manage only the projects where they are the manager.
func canManage(a Actor, p *ent.Project) bool {
	return a.IsOrgAdmin() || (a.Role == entuser.RoleProjectManager && p.ManagerID == a.UserID)
}

// load returns the project only if it exists in the actor's tenant AND the actor may see it.
// Otherwise it answers "not found" so other tenants' (or hidden) ids are never confirmed.
func (s *ProjectService) load(ctx context.Context, a Actor, id int) (*ent.Project, error) {
	p, err := s.projects.GetInTenant(ctx, a.TenantID, id)
	if err != nil {
		return nil, translate(err)
	}
	if a.IsOrgAdmin() || p.ManagerID == a.UserID {
		return p, nil
	}
	member, err := s.projects.IsMember(ctx, a.TenantID, p.ID, a.UserID)
	if err != nil {
		return nil, translate(err)
	}
	if !member {
		return nil, notFound("project not found")
	}
	return p, nil
}

func (s *ProjectService) checkManager(ctx context.Context, tenantID, managerID int) error {
	u, err := s.users.GetInTenant(ctx, tenantID, managerID)
	if err != nil {
		if ent.IsNotFound(err) {
			return invalid("manager must be an active user of your organization")
		}
		return err
	}
	if !u.IsActive || (u.Role != entuser.RoleProjectManager && u.Role != entuser.RoleOrgAdmin) {
		return invalid("manager must be an active project manager or organization admin")
	}
	return nil
}

func validDates(start, end *time.Time) error {
	if start != nil && end != nil && end.Before(*start) {
		return invalid("end_date cannot be before start_date")
	}
	return nil
}

// checkName stops two projects of one organization from sharing a name.
// Different organizations may use the same name.
func (s *ProjectService) checkName(ctx context.Context, tenantID int, name string) error {
	exists, err := s.projects.NameExists(ctx, tenantID, name)
	if err != nil {
		return translate(err)
	}
	if exists {
		return conflict("a project with this name already exists")
	}
	return nil
}

func (s *ProjectService) Create(ctx context.Context, a Actor, req dto.CreateProjectRequest) (*ent.Project, error) {
	if a.Role != entuser.RoleOrgAdmin && a.Role != entuser.RoleProjectManager {
		return nil, forbidden("not allowed to create projects")
	}
	if err := validDates(req.StartDate, req.EndDate); err != nil {
		return nil, err
	}
	managerID := a.UserID
	if req.ManagerID != nil && *req.ManagerID != a.UserID {
		if !a.IsOrgAdmin() {
			return nil, forbidden("only organization admins can assign another manager")
		}
		managerID = *req.ManagerID
	}
	if err := s.checkManager(ctx, a.TenantID, managerID); err != nil {
		return nil, translate(err)
	}
	name := strings.TrimSpace(req.Name)
	if err := s.checkName(ctx, a.TenantID, name); err != nil {
		return nil, err
	}
	p, err := s.projects.Create(ctx, a.TenantID, repository.ProjectInput{
		Name:        name,
		Description: req.Description,
		Status:      entproject.Status(req.Status),
		Priority:    entproject.Priority(req.Priority),
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		ManagerID:   managerID,
	})
	if err != nil {
		return nil, translate(err)
	}
	s.audit.Record(ctx, a, "project.created", "project", p.ID, map[string]any{"name": p.Name})
	s.notify.Notify(ctx, a, p.ManagerID, "project_manager_assigned",
		fmt.Sprintf("You are now the manager of project \"%s\"", p.Name), "project", p.ID)
	return p, nil
}

func (s *ProjectService) List(ctx context.Context, a Actor, status string, o ListOptions) ([]*ent.Project, int, error) {
	var f repository.ProjectFilter
	if status != "" {
		st := entproject.Status(status)
		if entproject.StatusValidator(st) != nil {
			return nil, 0, invalid("invalid status filter")
		}
		f.Status = &st
	}
	if !a.IsOrgAdmin() {
		uid := a.UserID
		f.VisibleTo = &uid
	}
	if o.Sort == "" {
		o.Sort, o.Desc = "created_at", true
	}
	items, total, err := s.projects.ListInTenant(ctx, a.TenantID, f, o)
	return items, total, translate(err)
}

func (s *ProjectService) Get(ctx context.Context, a Actor, id int) (*ent.Project, error) {
	return s.load(ctx, a, id)
}

func (s *ProjectService) Update(ctx context.Context, a Actor, id int, req dto.UpdateProjectRequest) (*ent.Project, error) {
	p, err := s.load(ctx, a, id)
	if err != nil {
		return nil, err
	}
	if !canManage(a, p) {
		return nil, forbidden("only the project manager or an organization admin can edit this project")
	}
	patch := repository.ProjectPatch{
		Description:    req.Description,
		StartDate:      req.StartDate,
		EndDate:        req.EndDate,
		ClearStartDate: req.ClearStartDate,
		ClearEndDate:   req.ClearEndDate,
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, invalid("name cannot be empty")
		}
		// only check a real rename, so older duplicates can still be edited
		if !strings.EqualFold(name, p.Name) {
			if err := s.checkName(ctx, a.TenantID, name); err != nil {
				return nil, err
			}
		}
		patch.Name = &name
	}
	if req.Status != nil {
		st := entproject.Status(*req.Status)
		patch.Status = &st
	}
	if req.Priority != nil {
		pr := entproject.Priority(*req.Priority)
		patch.Priority = &pr
	}
	if req.ManagerID != nil && *req.ManagerID != p.ManagerID {
		if !a.IsOrgAdmin() {
			return nil, forbidden("only organization admins can change the manager")
		}
		if err := s.checkManager(ctx, a.TenantID, *req.ManagerID); err != nil {
			return nil, translate(err)
		}
		patch.ManagerID = req.ManagerID
	}
	// validate the final dates (new value if sent, otherwise the stored one)
	start, end := p.StartDate, p.EndDate
	if req.StartDate != nil {
		start = req.StartDate
	}
	if req.EndDate != nil {
		end = req.EndDate
	}
	if req.ClearStartDate {
		start = nil
	}
	if req.ClearEndDate {
		end = nil
	}
	if err := validDates(start, end); err != nil {
		return nil, err
	}
	updated, err := s.projects.Update(ctx, a.TenantID, id, patch)
	if err != nil {
		return nil, translate(err)
	}
	s.audit.Record(ctx, a, "project.updated", "project", updated.ID, map[string]any{"name": updated.Name})
	if patch.ManagerID != nil {
		s.notify.Notify(ctx, a, *patch.ManagerID, "project_manager_assigned",
			fmt.Sprintf("You are now the manager of project \"%s\"", updated.Name), "project", updated.ID)
	}
	return updated, nil
}

func (s *ProjectService) Delete(ctx context.Context, a Actor, id int) error {
	p, err := s.load(ctx, a, id)
	if err != nil {
		return err
	}
	if !canManage(a, p) {
		return forbidden("only the project manager or an organization admin can delete this project")
	}
	n, err := s.projects.Delete(ctx, a.TenantID, id)
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return notFound("project not found")
	}
	s.audit.Record(ctx, a, "project.deleted", "project", id, map[string]any{"name": p.Name})
	return nil
}

func (s *ProjectService) ListMembers(ctx context.Context, a Actor, projectID int) ([]*ent.ProjectMember, error) {
	if _, err := s.load(ctx, a, projectID); err != nil {
		return nil, err
	}
	items, err := s.projects.ListMembers(ctx, a.TenantID, projectID)
	return items, translate(err)
}

func (s *ProjectService) AddMember(ctx context.Context, a Actor, projectID, userID int) error {
	p, err := s.load(ctx, a, projectID)
	if err != nil {
		return err
	}
	if !canManage(a, p) {
		return forbidden("only the project manager or an organization admin can add members")
	}
	u, err := s.users.GetInTenant(ctx, a.TenantID, userID)
	if err != nil {
		if ent.IsNotFound(err) {
			return invalid("user not found in your organization")
		}
		return translate(err)
	}
	if !u.IsActive {
		return invalid("user is not active")
	}
	if err := s.projects.AddMember(ctx, a.TenantID, projectID, userID); err != nil {
		if ent.IsConstraintError(err) {
			return conflict("user is already a member of this project")
		}
		return translate(err)
	}
	s.audit.Record(ctx, a, "project.member_added", "project", p.ID, map[string]any{"user_id": userID})
	s.notify.Notify(ctx, a, userID, "added_to_project",
		fmt.Sprintf("You were added to project \"%s\"", p.Name), "project", p.ID)
	return nil
}

func (s *ProjectService) RemoveMember(ctx context.Context, a Actor, projectID, userID int) error {
	p, err := s.load(ctx, a, projectID)
	if err != nil {
		return err
	}
	if !canManage(a, p) {
		return forbidden("only the project manager or an organization admin can remove members")
	}
	n, err := s.projects.RemoveMember(ctx, a.TenantID, projectID, userID)
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return notFound("member not found")
	}
	s.audit.Record(ctx, a, "project.member_removed", "project", p.ID, map[string]any{"user_id": userID})
	return nil
}
