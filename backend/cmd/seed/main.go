package main // Part of the "main" package

// Imports
import (
	"context"
	"fmt"
	"log"
	"os"

	// Imports
	"github.com/joho/godotenv"

	// Imports
	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
	"projectsphere/internal/config"
	"projectsphere/internal/database"
)

// Main
func main() {
	//   comes from load
	_ = godotenv.Load("../.env")

	// Call load, get cfg
	cfg, err := config.Load()

	// Stop if something failed
	if err != nil {
		log.Fatal(err)
	}

	// Ctx comes from background
	ctx := context.Background()

	// Call open, get store
	store, err := database.Open(ctx, cfg.DatabaseURL())

	// Stop if something failed
	if err != nil {
		log.Fatal(err)
	}
	// Runs when this function ends
	defer store.Close()

	// Run it and check for an error
	if err := store.Migrate(ctx); err != nil {
		log.Fatal(err)
	}

	// Email comes from env or default
	email := envOrDefault("SUPER_ADMIN_EMAIL", "superadmin@projectsphere.local")

	// Password comes from env or default
	password := envOrDefault("SUPER_ADMIN_PASSWORD", "ChangeMe123!")

	// Name comes from env or default
	name := envOrDefault("SUPER_ADMIN_NAME", "Super Admin")

	// Start a database query
	existing, err := store.Client.User.Query().Where(entuser.EmailEQ(email)).Only(ctx)

	// Check the condition
	if err == nil {
		fmt.Printf("Super admin already exists: %s\n", existing.Email)

		// Stop here
		return
	}

	// Call hash password, get password hash
	passwordHash, err := auth.HashPassword(password)

	// Stop if something failed
	if err != nil {
		log.Fatal(err)
	}

	// Start building a new row
	created, err := store.Client.User.Create().

		// Set name
		SetName(name).

		// Set email
		SetEmail(email).

		// Set password hash
		SetPasswordHash(passwordHash).

		// Set role
		SetRole(entuser.RoleSuperAdmin).

		// Set is active
		SetIsActive(true).

		// Save to the database
		Save(ctx)

	// Stop if something failed
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created super admin: %s (id=%d)\n", created.Email, created.ID)
}

// Env or default
func envOrDefault(key, fallback string) string {
	// Check the condition
	if value := os.Getenv(key); value != "" {
		return value // Return the result
	}
	return fallback // Return the result
}
