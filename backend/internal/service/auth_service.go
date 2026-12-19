package service

import (
	"context"
	"errors"
	"time"

	enttenant "projectsphere/ent/tenant"
	"projectsphere/internal/auth"
	"projectsphere/internal/repository"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	users  *repository.UserRepository
	secret string
}

func NewAuthService(users *repository.UserRepository, secret string) *AuthService {
	return &AuthService{users: users, secret: secret}
}

type LoginResult struct {
	Token string
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil || !user.IsActive {
		return nil, ErrInvalidCredentials
	}
	if err := auth.CheckPassword(password, user.PasswordHash); err != nil {
		return nil, ErrInvalidCredentials
	}
	if user.TenantID != nil {
		tenant, err := user.QueryTenant().Only(ctx)
		if err != nil || tenant.Status != enttenant.StatusActive {
			return nil, ErrInvalidCredentials
		}
	}
	token, err := auth.NewToken(s.secret, user.ID, user.Role, user.TenantID, 24*time.Hour)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Token: token}, nil
}

func (s *AuthService) Me(ctx context.Context, userID int) (interface{}, error) {
	return s.users.FindByID(ctx, userID)
}
