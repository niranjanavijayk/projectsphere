package repository

import (
	"context"

	"projectsphere/ent"
)

type PlatformRepository struct{ client *ent.Client }

func NewPlatformRepository(client *ent.Client) *PlatformRepository {
	return &PlatformRepository{client: client}
}

// Get returns the settings row, or nil when nothing has been saved yet.
func (r *PlatformRepository) Get(ctx context.Context) (*ent.PlatformSetting, error) {
	row, err := r.client.PlatformSetting.Query().First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return row, err
}

// Save updates the settings row, creating it the first time.
func (r *PlatformRepository) Save(ctx context.Context, supportEmail string, allowNew bool) error {
	row, err := r.Get(ctx)
	if err != nil {
		return err
	}
	if row == nil {
		return r.client.PlatformSetting.Create().
			SetSupportEmail(supportEmail).SetAllowNewOrganizations(allowNew).Exec(ctx)
	}
	return r.client.PlatformSetting.UpdateOne(row).
		SetSupportEmail(supportEmail).SetAllowNewOrganizations(allowNew).Exec(ctx)
}
