package repository // Part of the "repository" package

// Imports
import (
	"context"

	// Imports
	"projectsphere/ent"
)

// Data shape: platform repository
type PlatformRepository struct{ client *ent.Client }

// Create a new platform repository
func NewPlatformRepository(client *ent.Client) *PlatformRepository {
	// Return the result
	return &PlatformRepository{client: client}
}

// Get returns the settings row, or nil when nothing has been saved yet.
func (r *PlatformRepository) Get(ctx context.Context) (*ent.PlatformSetting, error) {
	// Start a database query
	row, err := r.client.PlatformSetting.Query().First(ctx)

	// Check the condition
	if ent.IsNotFound(err) {
		// Return the result
		return nil, nil
	}

	// Return the result
	return row, err
}

// Save updates the settings row, creating it the first time.
func (r *PlatformRepository) Save(ctx context.Context, supportEmail string, allowNew bool) error {
	// Call get, get row
	row, err := r.Get(ctx)

	// Stop if something failed
	if err != nil {
		return err // Return the error to the caller
	}

	// Check the condition
	if row == nil {
		// Return the result
		return r.client.PlatformSetting.Create().

			// Set support email
			SetSupportEmail(supportEmail).SetAllowNewOrganizations(allowNew).Exec(ctx)
	}

	// Return the result
	return r.client.PlatformSetting.UpdateOne(row).

		// Set support email
		SetSupportEmail(supportEmail).SetAllowNewOrganizations(allowNew).Exec(ctx)
}
