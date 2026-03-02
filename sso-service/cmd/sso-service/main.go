package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"sso-service/internal/auth/paseto"
	"sso-service/internal/config"
	"sso-service/internal/infra/repository"
	"sso-service/internal/infra/repository/postgres"
	"sso-service/internal/infra/repository/transport/http/handlers"
	"sso-service/internal/infra/repository/transport/http/router"
	"sso-service/internal/service"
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

	cache, err := repository.NewCacheRepository(ctx, cfg.Redis)
	if err != nil {
		slog.Error("error initializing cache connection", "error", err)
		os.Exit(1)
	}
	defer cache.Close()

	slog.Info("successfully connected to the cache server")

	token, err := paseto.New(cfg.Token)
	if err != nil {
		slog.Error("error initializing token service", "error", err)
		os.Exit(1)
	}

	userRepo := repository.NewUserRepository(db)
	refreshRepo := repository.NewRefreshRepository(cache)

	userService := service.NewUserService(userRepo, cache)
	userHandler := handlers.NewUserHandler(userService)

	authService := service.NewAuthService(
		userRepo,
		refreshRepo,
		token,
		mustParseDuration(cfg.Token.AccessDuration),
		mustParseDuration(cfg.Token.RefreshDuration),
	)
	authHandler := handlers.NewAuthHandler(authService)

	r, err := router.NewRouter(cfg, slog.Default(), token, userHandler, authHandler)
	if err != nil {
		slog.Error("error initializing router", "error", err)
		os.Exit(1)
	}

	listenAddr := cfg.HTTP.Addr
	slog.Info("starting the http server", "listen address", listenAddr)
	err = r.Serve(listenAddr)
	if err != nil {
		slog.Error("error starting the http server", "error", err)
		os.Exit(1)
	}
}

func mustParseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		panic(err)
	}
	return d
}
