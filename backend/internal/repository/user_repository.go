package repository // Database code lives here

// Imports
import (
	"context"

	// Imports
	"projectsphere/ent"
	entuser "projectsphere/ent/user"
)

// Users data access
type UserRepository struct {
	client *ent.Client // Database connection
}

// Creates the repository
func NewUserRepository(client *ent.Client) *UserRepository {
	// Store the client
	return &UserRepository{client: client}
}

// Find a user by email
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*ent.User, error) {
	// SELECT the one user with this email
	return r.client.User.Query().Where(entuser.EmailEQ(email)).Only(ctx)
}

// Find a user by id
func (r *UserRepository) FindByID(ctx context.Context, id int) (*ent.User, error) {
	// Get by primary key
	return r.client.User.Get(ctx, id)
}
