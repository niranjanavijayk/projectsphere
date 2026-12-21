package main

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

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"projectsphere/internal/config"
	"projectsphere/internal/database"
	"projectsphere/internal/logger"
	"projectsphere/internal/server"
)

func main() {
	// For local development, read ../.env. In Docker the variables
	// are already set, so a missing file is fine.
	_ = godotenv.Load("../.env")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	logg := logger.New(cfg.AppEnv)
	slog.SetDefault(logg)
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// ctx is cancelled when the user presses Ctrl+C or Docker sends SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := database.Open(ctx, cfg.DatabaseURL())
	if err != nil {
		logg.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer store.Close()

	// Development convenience: create/update tables automatically.
	if cfg.AppEnv != "production" {
		if err := store.Migrate(ctx); err != nil {
			logg.Error("database migration failed", "error", err)
			os.Exit(1)
		}
	}

	router := server.NewRouter(server.Deps{
		Logger:    logg,
		DB:        store,
		Client:    store.Client,
		JWTSecret: cfg.JWTSecret,
		UploadDir: cfg.UploadDir,
	})
	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logg.Info("server starting", "addr", srv.Addr, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logg.Error("server error", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	logg.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logg.Error("graceful shutdown failed", "error", err)
	}
	logg.Info("server stopped")
}
