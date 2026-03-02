package main

import (
	"context"
	"log/slog"
	"os"

	"sso-service/internal/config"
	"sso-service/internal/infra/repository/postgres"
	"sso-service/internal/infra/repository/redis"
	"sso-service/pkg/logger"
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

	db, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		slog.Error("error initializing postgres database connection", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("successfully connected to the postgres database", "db", cfg.Postgres.Connection)

	err = db.Migrate()
	if err != nil {
		slog.Error("error migrating database", "error", err)
		os.Exit(1)
	}

	slog.Info("successfully migrated the database", "error", err)

	cache, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		slog.Error("error initializing cache connection", "error", err)
		os.Exit(1)
	}
	defer cache.Close()

	slog.Info("successfully connected to the cache server")
}
