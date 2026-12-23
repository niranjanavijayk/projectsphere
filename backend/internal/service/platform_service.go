package service

import (
	"context"

	"projectsphere/internal/repository"
)

type PlatformSettings struct {
	SupportEmail          string
	AllowNewOrganizations bool
}

type PlatformService struct {
	settings *repository.PlatformRepository
	audit    *AuditService
}

func NewPlatformService(settings *repository.PlatformRepository, audit *AuditService) *PlatformService {
	return &PlatformService{settings: settings, audit: audit}
}

// Get returns the saved settings, or the defaults.
func (s *PlatformService) Get(ctx context.Context) (PlatformSettings, error) {
	row, err := s.settings.Get(ctx)
	if err != nil || row == nil {
		return PlatformSettings{AllowNewOrganizations: true}, translate(err)
	}
	return PlatformSettings{SupportEmail: row.SupportEmail, AllowNewOrganizations: row.AllowNewOrganizations}, nil
}

func (s *PlatformService) Update(ctx context.Context, actorID int, in PlatformSettings) error {
	if err := s.settings.Save(ctx, in.SupportEmail, in.AllowNewOrganizations); err != nil {
		return translate(err)
	}
	s.audit.RecordPlatform(ctx, actorID, "platform.settings_updated", "platform", 0,
		map[string]any{"allow_new_organizations": in.AllowNewOrganizations})
	return nil
}

// RequireRegistrationOpen fails when the Super Admin has paused new organizations.
func (s *PlatformService) RequireRegistrationOpen(ctx context.Context) error {
	current, err := s.Get(ctx)
	if err != nil {
		return err
	}
	if !current.AllowNewOrganizations {
		return forbidden("new organization registration is turned off in platform settings")
	}
	return nil
}
