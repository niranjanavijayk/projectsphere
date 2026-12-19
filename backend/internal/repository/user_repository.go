package repository

import (
	"context"

	"projectsphere/ent"
	entuser "projectsphere/ent/user"
)

type UserRepository struct {
	client *ent.Client
}

func NewUserRepository(client *ent.Client) *UserRepository {
	return &UserRepository{client: client}
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.client.User.Query().Where(entuser.EmailEQ(email)).Only(ctx)
}

func (r *UserRepository) FindByID(ctx context.Context, id int) (*ent.User, error) {
	return r.client.User.Get(ctx, id)
}
