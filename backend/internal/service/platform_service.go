package service // Part of the "service" package

// Imports
import (
	"context"

	// Imports
	"projectsphere/internal/repository"
)

// Data shape: platform settings
type PlatformSettings struct {
	SupportEmail          string // Field: support email
	AllowNewOrganizations bool   // Field: allow new organizations
}

// Data shape: platform service
type PlatformService struct {
	settings *repository.PlatformRepository
	audit    *AuditService
}

// Create a new platform service
func NewPlatformService(settings *repository.PlatformRepository, audit *AuditService) *PlatformService {
	// Return the result
	return &PlatformService{settings: settings, audit: audit}
}

// Get returns the saved settings, or the defaults.
func (s *PlatformService) Get(ctx context.Context) (PlatformSettings, error) {
	// Call get, get row
	row, err := s.settings.Get(ctx)

	// Stop if something failed
	if err != nil || row == nil {
		// Return the result
		return PlatformSettings{AllowNewOrganizations: true}, translate(err)
	}

	// Return the result
	return PlatformSettings{SupportEmail: row.SupportEmail, AllowNewOrganizations: row.AllowNewOrganizations}, nil
}

// SERVICE: Change a record
func (s *PlatformService) Update(ctx context.Context, actorID int, in PlatformSettings) error {
	// Run it and check for an error
	if err := s.settings.Save(ctx, in.SupportEmail, in.AllowNewOrganizations); err != nil {
		// Return the result
		return translate(err)
	}
	// Write an audit log line
	s.audit.RecordPlatform(ctx, actorID, "platform.settings_updated", "platform", 0,
		map[string]any{"allow_new_organizations": in.AllowNewOrganizations})
	return nil // Finished with no error
}

// RequireRegistrationOpen fails when the Super Admin has paused new organizations.
func (s *PlatformService) RequireRegistrationOpen(ctx context.Context) error {
	// Call get, get current
	current, err := s.Get(ctx)

	// Stop if something failed
	if err != nil {
		return err // Return the error to the caller
	}

	// Check the condition
	if !current.AllowNewOrganizations {
		// Stop with a "forbidden" error
		return forbidden("new organization registration is turned off in platform settings")
	}
	return nil // Finished with no error
}
