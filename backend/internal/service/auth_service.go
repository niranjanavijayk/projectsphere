package service // Business rules live here

// Imports
import (
	"context"
	"errors"
	"time"

	// Imports
	enttenant "projectsphere/ent/tenant"
	"projectsphere/internal/auth"
	"projectsphere/internal/repository"
)

// One error for every login failure
var ErrInvalidCredentials = errors.New("invalid credentials")

// Login rules
type AuthService struct {
	users  *repository.UserRepository // Reads users
	secret string                     // Signs tokens
}

// Creates the service
func NewAuthService(users *repository.UserRepository, secret string) *AuthService {
	// Store what it needs
	return &AuthService{users: users, secret: secret}
}

// What a login returns
type LoginResult struct {
	Token string // The token
}

// SERVICE: Sign in
func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	// Same error for every failure, so emails are not revealed
	user, err := s.users.FindByEmail(ctx, email)

	// Not found or inactive?
	if err != nil || !user.IsActive {
		// Reject
		return nil, ErrInvalidCredentials
	}

	// Compare password with stored hash
	if err := auth.CheckPassword(password, user.PasswordHash); err != nil {
		// Reject
		return nil, ErrInvalidCredentials
	}

	// Belongs to an organization? (Super Admin does not)
	if user.TenantID != nil {
		// Load the organization
		tenant, err := user.QueryTenant().Only(ctx)

		// Missing or inactive?
		if err != nil || tenant.Status != enttenant.StatusActive {
			// Reject
			return nil, ErrInvalidCredentials
		}
	}
	// Token is valid for 24 hours
	token, err := auth.NewToken(s.secret, user.ID, user.Role, user.TenantID, 24*time.Hour)

	// Could not make it?
	if err != nil {
		// Return the error
		return nil, err
	}

	// Success: return the token
	return &LoginResult{Token: token}, nil
}

// SERVICE: Current user
func (s *AuthService) Me(ctx context.Context, userID int) (interface{}, error) {
	// Ask the repository
	return s.users.FindByID(ctx, userID)
}
