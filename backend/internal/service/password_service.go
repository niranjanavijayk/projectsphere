package service // Part of the "service" package

// Imports
import (
	"context"
	"strings"
	"unicode"

	// Imports
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
	"projectsphere/internal/repository"
)

// Data shape: password service
type PasswordService struct {
	users *repository.UserRepository
	audit *AuditService
}

// Create a new password service
func NewPasswordService(users *repository.UserRepository, audit *AuditService) *PasswordService {
	// Return the result
	return &PasswordService{users: users, audit: audit}
}

// Strong password rule, then hash
func hashStrong(p string) (string, error) {
	var upper, lower, digit, symbol bool

	// Repeat for each of p
	for _, r := range p {
		// Choose one case
		switch {
		// When this case matches
		case unicode.IsUpper(r):
			// Keep a value in upper
			upper = true

		// When this case matches
		case unicode.IsLower(r):
			// Keep a value in lower
			lower = true

		// When this case matches
		case unicode.IsDigit(r):
			// Keep a value in digit
			digit = true

		// Otherwise
		default:
			// Keep a value in symbol
			symbol = true
		}
	}
	// bcrypt accepts at most 72 bytes.
	if len(p) < 8 || len(p) > 72 || !upper || !lower || !digit || !symbol {
		// Return the result
		return "", invalid("password needs 8-72 characters with upper and lower case, a number and a symbol")
	}

	// Return the result
	return auth.HashPassword(p)
}

// ResetByOrgAdmin: Project Managers and Team Members of the caller's own organization only.
func (s *PasswordService) ResetByOrgAdmin(ctx context.Context, a Actor, userID int, password string) error {
	// Check: is the caller not an Organization Admin?
	if !a.IsOrgAdmin() {
		// Stop with a "forbidden" error
		return forbidden("only organization admins can reset passwords")
	}

	// Call hash strong, get hash
	hash, err := hashStrong(password)

	// Stop if something failed
	if err != nil {
		return err // Return the error to the caller
	}

	// Call set password in tenant, get n
	n, err := s.users.SetPasswordInTenant(ctx, a.TenantID, userID, hash, entuser.RoleProjectManager, entuser.RoleTeamMember)

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if n == 0 {
		// Stop with a "not found" error
		return notFound("user not found")
	}
	// Write an audit log line
	s.audit.Record(ctx, a, "user.password_reset", "user", userID, nil)
	return nil // Finished with no error
}

// ResetOrgAdmin is for the Super Admin. The route is protected by RequireRole.
func (s *PasswordService) ResetOrgAdmin(ctx context.Context, actorID, tenantID int, email, password string) error {
	// Call hash strong, get hash
	hash, err := hashStrong(password)

	// Stop if something failed
	if err != nil {
		return err // Return the error to the caller
	}

	// Call org admin ID, get id
	id, err := s.users.OrgAdminID(ctx, tenantID, strings.TrimSpace(email))

	// Stop if something failed
	if err != nil {
		// Return the result
		return translate(err)
	}

	// Check the condition
	if _, err := s.users.SetPasswordInTenant(ctx, tenantID, id, hash, entuser.RoleOrgAdmin); err != nil {
		// Return the result
		return translate(err)
	}
	// Write an audit log line
	s.audit.RecordPlatform(ctx, actorID, "org_admin.password_reset", "user", id, map[string]any{"tenant_id": tenantID})
	return nil // Finished with no error
}
