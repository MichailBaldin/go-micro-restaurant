package main

import (
	"context"
	"log/slog"
	"os"

	"order-service/internal/config"
	"order-service/internal/storage/postgres"
	"order-service/pkg/logger"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("error loading env variables", "error", err)
		os.Exit(1)
	}

	logger.Set(cfg.App)

	slog.Info("starting the application", "app", cfg.App.Name, "env", cfg.App.Env)

	ctx := context.Background()
	db, err := postgres.New(ctx, cfg.DB)
	if err != nil {
		slog.Info("error initializing database connection", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("successfully connected to the database", "db", cfg.DB.Connection)

	err = db.Migrate()
	if err != nil {
		slog.Error("error migrating database", "error", err)
		os.Exit(1)
	}

	slog.Info("successfully migrated the database")
}
