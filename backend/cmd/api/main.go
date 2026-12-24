package main // Part of the "main" package

// Imports
import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	// Imports
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	// Imports
	"projectsphere/internal/config"
	"projectsphere/internal/database"
	"projectsphere/internal/logger"
	"projectsphere/internal/server"
)

// Main
func main() {
	// For local development, read ../.env. In Docker the variables
	// are already set, so a missing file is fine.
	_ = godotenv.Load("../.env")

	// Read settings from environment variables
	cfg, err := config.Load()

	// Stop if something failed
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	// Logg comes from new
	logg := logger.New(cfg.AppEnv)
	slog.SetDefault(logg)

	// Check the condition
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// ctx is cancelled when the user presses Ctrl+C or Docker sends SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// Runs when this function ends
	defer stop()

	// Connect to PostgreSQL
	store, err := database.Open(ctx, cfg.DatabaseURL())

	// Stop if something failed
	if err != nil {
		logg.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	// Runs when this function ends
	defer store.Close()

	// Bring the database up to date before serving requests.
	// Update the database tables before serving
	if err := store.Migrate(ctx); err != nil {
		logg.Error("database migration failed", "error", err)
		os.Exit(1)
	}

	// Create all routes
	router := server.NewRouter(server.Deps{
		Logger:    logg,          // Fill in logger
		DB:        store,         // Fill in db
		Client:    store.Client,  // Fill in client
		JWTSecret: cfg.JWTSecret, // Fill in jwtsecret
		UploadDir: cfg.UploadDir, // Fill in upload dir
	})

	// Build srv
	srv := &http.Server{
		Addr:              ":" + cfg.AppPort, // Fill in addr
		Handler:           router,            // Fill in handler
		ReadHeaderTimeout: 5 * time.Second,   // Fill in read header timeout
	}

	// Run the server in a goroutine so main can wait for shutdown
	go func() {
		logg.Info("server starting", "addr", srv.Addr, "env", cfg.AppEnv)

		// Run it and check for an error
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logg.Error("server error", "error", err)
			stop()
		}
	}()

	// Wait here until Ctrl+C or Docker stop
	<-ctx.Done()
	logg.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// Runs when this function ends
	defer cancel()

	// Run it and check for an error
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logg.Error("graceful shutdown failed", "error", err)
	}
	logg.Info("server stopped")
}
