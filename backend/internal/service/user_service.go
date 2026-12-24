package service // Part of the "service" package

// Imports
import (
	"context"
	"strings"

	// Imports
	"projectsphere/ent"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/dto"
	"projectsphere/internal/repository"
)

// Data shape: user service
type UserService struct {
	users *repository.UserRepository
	audit *AuditService
}

// Create a new user service
func NewUserService(users *repository.UserRepository, audit *AuditService) *UserService {
	// Return the result
	return &UserService{users: users, audit: audit}
}

// Data shape: user list filter
type UserListFilter struct {
	Role   string // Field: role
	Active *bool  // Field: active
}

// Org Admin adds a person
func (s *UserService) Create(ctx context.Context, a Actor, req dto.CreateUserRequest) (*ent.User, error) {
	// Check: is the caller not an Organization Admin?
	if !a.IsOrgAdmin() {
		// Stop with a "forbidden" error
		return nil, forbidden("only organization admins can create users")
	}

	// Role comes from role
	role := entuser.Role(req.Role)

	// Check the condition
	if role == entuser.RoleSuperAdmin || entuser.RoleValidator(role) != nil {
		// Stop with a "invalid" error
		return nil, invalid("invalid role")
	}

	// Call hash strong, get hash
	hash, err := hashStrong(req.Password)

	// Stop if something failed
	if err != nil {
		// Return the error to the caller
		return nil, err
	}

	// Call create in tenant, get u
	u, err := s.users.CreateInTenant(ctx, a.TenantID, repository.NewUser{
		Name:         strings.TrimSpace(req.Name),  // Fill in name
		Email:        strings.TrimSpace(req.Email), // Fill in email
		PasswordHash: hash,                         // Fill in password hash
		Role:         role,                         // Fill in role
	})

	// Stop if something failed
	if err != nil {
		// Check the condition
		if ent.IsConstraintError(err) {
			// Stop with a "conflict" error
			return nil, conflict("a user with this email already exists")
		}
		// Turn a database error into an app error
		return nil, translate(err)
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "user.created", "user", u.ID, map[string]any{"email": u.Email, "role": u.Role.String()})

	// Return the result
	return u, nil
}

// SERVICE: Get a page of records
func (s *UserService) List(ctx context.Context, a Actor, f UserListFilter, o ListOptions) ([]*ent.User, int, error) {
	// Check the condition
	if a.Role != entuser.RoleOrgAdmin && a.Role != entuser.RoleProjectManager {
		// Return the result
		return nil, 0, forbidden("not allowed to list users")
	}
	repoFilter := repository.UserFilter{Active: f.Active} // Build repo filter

	// Check the condition
	if f.Role != "" {
		// Role comes from role
		role := entuser.Role(f.Role)

		// Check the condition
		if entuser.RoleValidator(role) != nil || role == entuser.RoleSuperAdmin {
			// Return the result
			return nil, 0, invalid("invalid role filter")
		}

		// Set role
		repoFilter.Role = &role
	}

	// Call list in tenant and get results
	items, total, err := s.users.ListInTenant(ctx, a.TenantID, repoFilter, o)

	// Return the result
	return items, total, translate(err)
}

// SERVICE: Get one record
func (s *UserService) Get(ctx context.Context, a Actor, id int) (*ent.User, error) {
	// Check the condition
	if a.Role != entuser.RoleOrgAdmin && a.Role != entuser.RoleProjectManager {
		// Stop with a "forbidden" error
		return nil, forbidden("not allowed to view users")
	}

	// Call get in tenant, get u
	u, err := s.users.GetInTenant(ctx, a.TenantID, id)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Return the result
	return u, nil
}

// SERVICE: Change a record
func (s *UserService) Update(ctx context.Context, a Actor, id int, req dto.UpdateUserRequest) (*ent.User, error) {
	// Check: is the caller not an Organization Admin?
	if !a.IsOrgAdmin() {
		// Stop with a "forbidden" error
		return nil, forbidden("only organization admins can update users")
	}
	patch := repository.UserPatch{IsActive: req.IsActive} // Build patch

	// Was name sent?
	if req.Name != nil {
		// Name comes from trim space
		name := strings.TrimSpace(*req.Name)

		// Check the condition
		if name == "" {
			// Stop with a "invalid" error
			return nil, invalid("name cannot be empty")
		}

		// Set name
		patch.Name = &name
	}

	// Was role sent?
	if req.Role != nil {
		// Role comes from role
		role := entuser.Role(*req.Role)

		// Check the condition
		if role == entuser.RoleSuperAdmin || entuser.RoleValidator(role) != nil {
			// Stop with a "invalid" error
			return nil, invalid("invalid role")
		}

		// Set role
		patch.Role = &role
	}
	// An admin cannot lock themselves out
	// Safety: an admin must not lock themselves out.
	if id == a.UserID {
		// Was is active sent?
		if req.IsActive != nil && !*req.IsActive {
			// Stop with a "invalid" error
			return nil, invalid("you cannot deactivate your own account")
		}

		// Was role sent?
		if patch.Role != nil && *patch.Role != a.Role {
			// Stop with a "invalid" error
			return nil, invalid("you cannot change your own role")
		}
	}

	// Call update in tenant, get u
	u, err := s.users.UpdateInTenant(ctx, a.TenantID, id, patch)

	// Stop if something failed
	if err != nil {
		// Turn a database error into an app error
		return nil, translate(err)
	}

	// Keep a value in changed
	changed := []string{}

	// Was name sent?
	if req.Name != nil {
		// Changed comes from append
		changed = append(changed, "name")
	}

	// Was role sent?
	if req.Role != nil {
		// Changed comes from append
		changed = append(changed, "role")
	}

	// Was is active sent?
	if req.IsActive != nil {
		// Changed comes from append
		changed = append(changed, "is_active")
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "user.updated", "user", u.ID, map[string]any{"fields": changed})

	// Return the result
	return u, nil
}
