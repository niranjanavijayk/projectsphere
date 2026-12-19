package service

import (
	"context"
	"strings"

	"projectsphere/ent"
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
	"projectsphere/internal/dto"
	"projectsphere/internal/repository"
)

type UserService struct {
	users *repository.UserRepository
	audit *AuditService
}

func NewUserService(users *repository.UserRepository, audit *AuditService) *UserService {
	return &UserService{users: users, audit: audit}
}

type UserListFilter struct {
	Role   string
	Active *bool
}

func (s *UserService) Create(ctx context.Context, a Actor, req dto.CreateUserRequest) (*ent.User, error) {
	if !a.IsOrgAdmin() {
		return nil, forbidden("only organization admins can create users")
	}
	role := entuser.Role(req.Role)
	if role == entuser.RoleSuperAdmin || entuser.RoleValidator(role) != nil {
		return nil, invalid("invalid role")
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	u, err := s.users.CreateInTenant(ctx, a.TenantID, repository.NewUser{
		Name:         strings.TrimSpace(req.Name),
		Email:        strings.TrimSpace(req.Email),
		PasswordHash: hash,
		Role:         role,
	})
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, conflict("a user with this email already exists")
		}
		return nil, translate(err)
	}
	s.audit.Record(ctx, a, "user.created", "user", u.ID, map[string]any{"email": u.Email, "role": u.Role.String()})
	return u, nil
}

func (s *UserService) List(ctx context.Context, a Actor, f UserListFilter, o ListOptions) ([]*ent.User, int, error) {
	if a.Role != entuser.RoleOrgAdmin && a.Role != entuser.RoleProjectManager {
		return nil, 0, forbidden("not allowed to list users")
	}
	repoFilter := repository.UserFilter{Active: f.Active}
	if f.Role != "" {
		role := entuser.Role(f.Role)
		if entuser.RoleValidator(role) != nil || role == entuser.RoleSuperAdmin {
			return nil, 0, invalid("invalid role filter")
		}
		repoFilter.Role = &role
	}
	items, total, err := s.users.ListInTenant(ctx, a.TenantID, repoFilter, o)
	return items, total, translate(err)
}

func (s *UserService) Get(ctx context.Context, a Actor, id int) (*ent.User, error) {
	if a.Role != entuser.RoleOrgAdmin && a.Role != entuser.RoleProjectManager {
		return nil, forbidden("not allowed to view users")
	}
	u, err := s.users.GetInTenant(ctx, a.TenantID, id)
	if err != nil {
		return nil, translate(err)
	}
	return u, nil
}

func (s *UserService) Update(ctx context.Context, a Actor, id int, req dto.UpdateUserRequest) (*ent.User, error) {
	if !a.IsOrgAdmin() {
		return nil, forbidden("only organization admins can update users")
	}
	patch := repository.UserPatch{IsActive: req.IsActive}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, invalid("name cannot be empty")
		}
		patch.Name = &name
	}
	if req.Role != nil {
		role := entuser.Role(*req.Role)
		if role == entuser.RoleSuperAdmin || entuser.RoleValidator(role) != nil {
			return nil, invalid("invalid role")
		}
		patch.Role = &role
	}
	// Safety: an admin must not lock themselves out.
	if id == a.UserID {
		if req.IsActive != nil && !*req.IsActive {
			return nil, invalid("you cannot deactivate your own account")
		}
		if patch.Role != nil && *patch.Role != a.Role {
			return nil, invalid("you cannot change your own role")
		}
	}
	u, err := s.users.UpdateInTenant(ctx, a.TenantID, id, patch)
	if err != nil {
		return nil, translate(err)
	}
	changed := []string{}
	if req.Name != nil {
		changed = append(changed, "name")
	}
	if req.Role != nil {
		changed = append(changed, "role")
	}
	if req.IsActive != nil {
		changed = append(changed, "is_active")
	}
	s.audit.Record(ctx, a, "user.updated", "user", u.ID, map[string]any{"fields": changed})
	return u, nil
}
