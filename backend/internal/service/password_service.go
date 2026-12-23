package service

import (
	"context"
	"strings"
	"unicode"

	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
	"projectsphere/internal/repository"
)

type PasswordService struct {
	users *repository.UserRepository
	audit *AuditService
}

func NewPasswordService(users *repository.UserRepository, audit *AuditService) *PasswordService {
	return &PasswordService{users: users, audit: audit}
}

func hashStrong(p string) (string, error) {
	var upper, lower, digit, symbol bool
	for _, r := range p {
		switch {
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case unicode.IsDigit(r):
			digit = true
		default:
			symbol = true
		}
	}
	// bcrypt accepts at most 72 bytes.
	if len(p) < 8 || len(p) > 72 || !upper || !lower || !digit || !symbol {
		return "", invalid("password needs 8-72 characters with upper and lower case, a number and a symbol")
	}
	return auth.HashPassword(p)
}

// ResetByOrgAdmin: Project Managers and Team Members of the caller's own organization only.
func (s *PasswordService) ResetByOrgAdmin(ctx context.Context, a Actor, userID int, password string) error {
	if !a.IsOrgAdmin() {
		return forbidden("only organization admins can reset passwords")
	}
	hash, err := hashStrong(password)
	if err != nil {
		return err
	}
	n, err := s.users.SetPasswordInTenant(ctx, a.TenantID, userID, hash, entuser.RoleProjectManager, entuser.RoleTeamMember)
	if err != nil {
		return translate(err)
	}
	if n == 0 {
		return notFound("user not found")
	}
	s.audit.Record(ctx, a, "user.password_reset", "user", userID, nil)
	return nil
}

// ResetOrgAdmin is for the Super Admin. The route is protected by RequireRole.
func (s *PasswordService) ResetOrgAdmin(ctx context.Context, actorID, tenantID int, email, password string) error {
	hash, err := hashStrong(password)
	if err != nil {
		return err
	}
	id, err := s.users.OrgAdminID(ctx, tenantID, strings.TrimSpace(email))
	if err != nil {
		return translate(err)
	}
	if _, err := s.users.SetPasswordInTenant(ctx, tenantID, id, hash, entuser.RoleOrgAdmin); err != nil {
		return translate(err)
	}
	s.audit.RecordPlatform(ctx, actorID, "org_admin.password_reset", "user", id, map[string]any{"tenant_id": tenantID})
	return nil
}
