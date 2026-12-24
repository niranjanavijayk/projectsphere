package service // Part of the "service" package

// Imports
import (
	"context"
	"fmt"
	"strings"
	"time"

	// Imports
	"projectsphere/ent"
	entproject "projectsphere/ent/project"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/dto"
	"projectsphere/internal/repository"
)

// Data shape: project service
type ProjectService struct {
	projects *repository.ProjectRepository
	users    *repository.UserRepository
	notify   *NotificationService
	audit    *AuditService
}

// Create a new project service
func NewProjectService(projects *repository.ProjectRepository, users *repository.UserRepository, notify *NotificationService, audit *AuditService) *ProjectService {
	// Return the result
	return &ProjectService{projects: projects, users: users, notify: notify, audit: audit}
}

// canManage: Org Admins manage every project of their tenant,
// Project Managers manage only the projects where they are the manager.
// RULE: Org Admin, or the manager of this project
func canManage(a Actor, p *ent.Project) bool {
	// Return the result
	return a.IsOrgAdmin() || (a.Role == entuser.RoleProjectManager && p.ManagerID == a.UserID)
}

// load returns the project only if it exists in the actor's tenant AND the actor may see it.
// Otherwise it answers "not found" so other tenants' (or hidden) ids are never confirmed.
// Hidden or other-organization projects give 404
func (s *ProjectService) load(ctx context.Context, a Actor, id int) (*ent.Project, error) {
	// Call get in tenant, get p
	p, err := s.projects.GetInTenant(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Is an Organization Admin?
	if a.IsOrgAdmin() || p.ManagerID == a.UserID {
		// Return the result
		return p, nil
	}

	// Call is member, get member
	member, err := s.projects.IsMember(ctx, a.TenantID, p.ID, a.UserID)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Check the condition
	if !member {
		// Stop with a "not found" error
		return nil, notFound("project not found")
	}

	// Return the result
	return p, nil
}

// Check manager
func (s *ProjectService) checkManager(ctx context.Context, tenantID, managerID int) error {
	// Call get in tenant, get u
	u, err := s.users.GetInTenant(ctx, tenantID, managerID)

	// Stop if something failed
	if err != nil {
		// Check the condition
		if ent.IsNotFound(err) {
			// Stop with a "invalid" error
			return invalid("manager must be an active user of your organization")
		}
		return err // Return the error to the caller
	}

	// Check the condition
	if !u.IsActive || (u.Role != entuser.RoleProjectManager && u.Role != entuser.RoleOrgAdmin) {
		// Stop with a "invalid" error
		return invalid("manager must be an active project manager or organization admin")
	}
	return nil // Finished with no error
}

// Valid dates
func validDates(start, end *time.Time) error {
	// Check the condition
	if start != nil && end != nil && end.Before(*start) {
		// Stop with a "invalid" error
		return invalid("end_date cannot be before start_date")
	}
	return nil // Finished with no error
}

// checkName stops two projects of one organization from sharing a name.
// Different organizations may use the same name.
// Project names are unique inside one organization
func (s *ProjectService) checkName(ctx context.Context, tenantID int, name string) error {
	// Call name exists, get exists
	exists, err := s.projects.NameExists(ctx, tenantID, name)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if exists {
		// Stop with a "conflict" error
		return conflict("a project with this name already exists")
	}
	return nil // Finished with no error
}

// SERVICE: Add a new record
func (s *ProjectService) Create(ctx context.Context, a Actor, req dto.CreateProjectRequest) (*ent.Project, error) {
	// Check the condition
	if a.Role != entuser.RoleOrgAdmin && a.Role != entuser.RoleProjectManager {
		// Stop with a "forbidden" error
		return nil, forbidden("not allowed to create projects")
	}

	// Run it and check for an error
	if err := validDates(req.StartDate, req.EndDate); err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Keep a value in manager ID
	managerID := a.UserID

	// Was manager ID sent?
	if req.ManagerID != nil && *req.ManagerID != a.UserID {
		// Check: is the caller not an Organization Admin?
		if !a.IsOrgAdmin() {
			// Stop with a "forbidden" error
			return nil, forbidden("only organization admins can assign another manager")
		}

		// Keep a value in manager ID
		managerID = *req.ManagerID
	}

	// Run it and check for an error
	if err := s.checkManager(ctx, a.TenantID, managerID); err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Name comes from trim space
	name := strings.TrimSpace(req.Name)

	// Run it and check for an error
	if err := s.checkName(ctx, a.TenantID, name); err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Call create, get p
	p, err := s.projects.Create(ctx, a.TenantID, repository.ProjectInput{
		Name:        name,                              // Fill in name
		Description: req.Description,                   // Fill in description
		Status:      entproject.Status(req.Status),     // Fill in status
		Priority:    entproject.Priority(req.Priority), // Fill in priority
		StartDate:   req.StartDate,                     // Fill in start date
		EndDate:     req.EndDate,                       // Fill in end date
		ManagerID:   managerID,                         // Fill in manager ID
	})

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "project.created", "project", p.ID, map[string]any{"name": p.Name})
	// Send an in-app notification
	s.notify.Notify(ctx, a, p.ManagerID, "project_manager_assigned",
		fmt.Sprintf("You are now the manager of project \"%s\"", p.Name), "project", p.ID)

	// Return the result
	return p, nil
}

// SERVICE: Get a page of records
func (s *ProjectService) List(ctx context.Context, a Actor, status string, o ListOptions) ([]*ent.Project, int, error) {
	var f repository.ProjectFilter

	// Check the condition
	if status != "" {
		// St comes from status
		st := entproject.Status(status)

		// Check the condition
		if entproject.StatusValidator(st) != nil {
			// Return the result
			return nil, 0, invalid("invalid status filter")
		}

		// Set status
		f.Status = &st
	}
	// Check: is the caller not an Organization Admin?
	if !a.IsOrgAdmin() {
		// Keep a value in uid
		uid := a.UserID

		// Set visible to
		f.VisibleTo = &uid
	}

	// Check the condition
	if o.Sort == "" {
		o.Sort, o.Desc = "created_at", true
	}

	// Call list in tenant and get results
	items, total, err := s.projects.ListInTenant(ctx, a.TenantID, f, o)

	// Return the result
	return items, total, translate(err)
}

// SERVICE: Get one record
func (s *ProjectService) Get(ctx context.Context, a Actor, id int) (*ent.Project, error) {
	// Return the result
	return s.load(ctx, a, id)
}

// SERVICE: Change a record
func (s *ProjectService) Update(ctx context.Context, a Actor, id int, req dto.UpdateProjectRequest) (*ent.Project, error) {
	// Call load, get p
	p, err := s.load(ctx, a, id)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}
	// Not the manager or admin: refuse
	if !canManage(a, p) {
		// Stop with a "forbidden" error
		return nil, forbidden("only the project manager or an organization admin can edit this project")
	}
	patch := repository.ProjectPatch{ // Build patch
		Description:    req.Description,    // Fill in description
		StartDate:      req.StartDate,      // Fill in start date
		EndDate:        req.EndDate,        // Fill in end date
		ClearStartDate: req.ClearStartDate, // Fill in clear start date
		ClearEndDate:   req.ClearEndDate,   // Fill in clear end date
	}

	// Was name sent?
	if req.Name != nil {
		// Name comes from trim space
		name := strings.TrimSpace(*req.Name)

		// Check the condition
		if name == "" {
			// Stop with a "invalid" error
			return nil, invalid("name cannot be empty")
		}
		// only check a real rename, so older duplicates can still be edited
		if !strings.EqualFold(name, p.Name) {
			// Run it and check for an error
			if err := s.checkName(ctx, a.TenantID, name); err != nil {
				// Return the error to the caller
				return nil, err
			}
		}

		// Set name
		patch.Name = &name
	}

	// Was status sent?
	if req.Status != nil {
		// St comes from status
		st := entproject.Status(*req.Status)

		// Set status
		patch.Status = &st
	}

	// Was priority sent?
	if req.Priority != nil {
		// Pr comes from priority
		pr := entproject.Priority(*req.Priority)

		// Set priority
		patch.Priority = &pr
	}

	// Was manager ID sent?
	if req.ManagerID != nil && *req.ManagerID != p.ManagerID {
		// Check: is the caller not an Organization Admin?
		if !a.IsOrgAdmin() {
			// Stop with a "forbidden" error
			return nil, forbidden("only organization admins can change the manager")
		}

		// Run it and check for an error
		if err := s.checkManager(ctx, a.TenantID, *req.ManagerID); err != nil {
			// Turn a database error into an app error
			return nil, translate(err)
		}

		// Set manager ID
		patch.ManagerID = req.ManagerID
	}
	// validate the final dates (new value if sent, otherwise the stored one)
	start, end := p.StartDate, p.EndDate

	// Was start date sent?
	if req.StartDate != nil {
		// Keep a value in start
		start = req.StartDate
	}

	// Was end date sent?
	if req.EndDate != nil {
		// Keep a value in end
		end = req.EndDate
	}

	// Check the condition
	if req.ClearStartDate {
		// Keep a value in start
		start = nil
	}

	// Check the condition
	if req.ClearEndDate {
		// Keep a value in end
		end = nil
	}

	// Run it and check for an error
	if err := validDates(start, end); err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Call update, get updated
	updated, err := s.projects.Update(ctx, a.TenantID, id, patch)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "project.updated", "project", updated.ID, map[string]any{"name": updated.Name})

	// Was manager ID sent?
	if patch.ManagerID != nil {
		// Send an in-app notification
		s.notify.Notify(ctx, a, *patch.ManagerID, "project_manager_assigned",
			fmt.Sprintf("You are now the manager of project \"%s\"", updated.Name), "project", updated.ID)
	}

	// Return the result
	return updated, nil
}

// SERVICE: Remove a record
func (s *ProjectService) Delete(ctx context.Context, a Actor, id int) error {
	// Call load, get p
	p, err := s.load(ctx, a, id)

	// Stop if something failed
	if err != nil {
		return err // Return the error to the caller
	}
	// Not the manager or admin: refuse
	if !canManage(a, p) {
		// Stop with a "forbidden" error
		return forbidden("only the project manager or an organization admin can delete this project")
	}

	// Call delete, get n
	n, err := s.projects.Delete(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if n == 0 {
		// Stop with a "not found" error
		return notFound("project not found")
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "project.deleted", "project", id, map[string]any{"name": p.Name})
	return nil // Finished with no error
}

// SERVICE: People on a project
func (s *ProjectService) ListMembers(ctx context.Context, a Actor, projectID int) ([]*ent.ProjectMember, error) {
	// Check the condition
	if _, err := s.load(ctx, a, projectID); err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Call list members, get items
	items, err := s.projects.ListMembers(ctx, a.TenantID, projectID)

	// Return the result
	return items, translate(err)
}

// Add a user to a project
func (s *ProjectService) AddMember(ctx context.Context, a Actor, projectID, userID int) error {
	// Call load, get p
	p, err := s.load(ctx, a, projectID)

	// Stop if something failed
	if err != nil {
		return err // Return the error to the caller
	}
	// Not the manager or admin: refuse
	if !canManage(a, p) {
		// Stop with a "forbidden" error
		return forbidden("only the project manager or an organization admin can add members")
	}

	// Call get in tenant, get u
	u, err := s.users.GetInTenant(ctx, a.TenantID, userID)

	// Stop if something failed
	if err != nil {
		// Check the condition
		if ent.IsNotFound(err) {
			// Stop with a "invalid" error
			return invalid("user not found in your organization")
		}

		// Return the result
		return translate(err)
	}

	// Check the condition
	if !u.IsActive {
		// Stop with a "invalid" error
		return invalid("user is not active")
	}

	// Run it and check for an error
	if err := s.projects.AddMember(ctx, a.TenantID, projectID, userID); err != nil {
		// Check the condition
		if ent.IsConstraintError(err) {
			// Stop with a "conflict" error
			return conflict("user is already a member of this project")
		}

		// Return the result
		return translate(err)
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "project.member_added", "project", p.ID, map[string]any{"user_id": userID})
	// Send an in-app notification
	s.notify.Notify(ctx, a, userID, "added_to_project",
		fmt.Sprintf("You were added to project \"%s\"", p.Name), "project", p.ID)
	return nil // Finished with no error
}

// SERVICE: Remove a person from a project
func (s *ProjectService) RemoveMember(ctx context.Context, a Actor, projectID, userID int) error {
	// Call load, get p
	p, err := s.load(ctx, a, projectID)

	// Stop if something failed
	if err != nil {
		return err // Return the error to the caller
	}
	// Not the manager or admin: refuse
	if !canManage(a, p) {
		// Stop with a "forbidden" error
		return forbidden("only the project manager or an organization admin can remove members")
	}

	// Call remove member, get n
	n, err := s.projects.RemoveMember(ctx, a.TenantID, projectID, userID)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if n == 0 {
		// Stop with a "not found" error
		return notFound("member not found")
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "project.member_removed", "project", p.ID, map[string]any{"user_id": userID})
	return nil // Finished with no error
}
