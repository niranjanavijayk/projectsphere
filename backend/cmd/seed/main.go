package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"

	entuser "projectsphere/ent/user"
	"projectsphere/internal/auth"
	"projectsphere/internal/config"
	"projectsphere/internal/database"
)

func main() {
	_ = godotenv.Load("../.env")

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	store, err := database.Open(ctx, cfg.DatabaseURL())
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		log.Fatal(err)
	}

	email := envOrDefault("SUPER_ADMIN_EMAIL", "superadmin@projectsphere.local")
	password := envOrDefault("SUPER_ADMIN_PASSWORD", "ChangeMe123!")
	name := envOrDefault("SUPER_ADMIN_NAME", "Super Admin")

	existing, err := store.Client.User.Query().Where(entuser.EmailEQ(email)).Only(ctx)
	if err == nil {
		fmt.Printf("Super admin already exists: %s\n", existing.Email)
		return
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		log.Fatal(err)
	}
	created, err := store.Client.User.Create().
		SetName(name).
		SetEmail(email).
		SetPasswordHash(passwordHash).
		SetRole(entuser.RoleSuperAdmin).
		SetIsActive(true).
		Save(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Created super admin: %s (id=%d)\n", created.Email, created.ID)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
