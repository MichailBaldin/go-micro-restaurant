package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "sso-service/docs"
	"sso-service/internal/auth/paseto"
	"sso-service/internal/config"
	"sso-service/internal/infra/repository"
	"sso-service/internal/infra/repository/postgres"
	"sso-service/internal/infra/repository/transport/http/handlers"
	"sso-service/internal/infra/repository/transport/http/router"
	"sso-service/internal/monitoring"
	"sso-service/internal/service"
	"sso-service/pkg/logger"
)

// @title				Restaurant SSO API
// @version			1.0
// @description		Authentication and user management service for the restaurant system.
//
// @license.name		MIT
// @license.url		https://opensource.org/licenses/MIT
//
// @BasePath		/v1
// @schemes			http
//
// @securityDefinitions.apikey	BearerAuth
// @in						header
// @name				Authorization
// @description		Type "Bearer" followed by a space and the access token.
func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("error loading env variables", "error", err)
		os.Exit(1)
	}

	logger.Set(cfg.App)

	slog.Info("starting the application", "app", cfg.App.Name, "env", cfg.App.Env)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	db, err := postgres.New(ctx, cfg.Postgres)
	if err != nil {
		slog.Error("error initializing postgres database connection", "error", err)
		os.Exit(1)
	}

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

	shutdownCh := make(chan struct{}, 1)
	adminHandler := handlers.NewAdminHandler(cfg.Admin.ShutdownToken, func() {
		select {
		case shutdownCh <- struct{}{}:
		default:
		}
	})

	healthHandler := handlers.NewHealthHandler(db, cache)

	metrics := monitoring.New()

	r, err := router.NewRouter(cfg, slog.Default(), token, userHandler, authHandler, healthHandler, adminHandler, metrics)
	if err != nil {
		slog.Error("error initializing router", "error", err)
		os.Exit(1)
	}

	listenAddr := cfg.HTTP.Addr
	srv := &http.Server{
		Addr:    listenAddr,
		Handler: r.Engine,
	}

	srvErrCh := make(chan error, 1)
	go func() {
		slog.Info("starting the http server", "listen_address", listenAddr)
		srvErrCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	case <-shutdownCh:
		slog.Info("shutdown requested via admin endpoint")
	case err := <-srvErrCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server error", "error", err)
			os.Exit(1)
		}
	}

	shutdownTimeout := mustParseDurationOr(cfg.Admin.ShutdownTimeout, 10*time.Second)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown error", "error", err)
	}

	cache.Close()
	db.Close()

	slog.Info("shutdown complete")
}

func mustParseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		panic(err)
	}
	return d
}

func mustParseDurationOr(s string, def time.Duration) time.Duration {
	if s == "" {
		return def
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return def
	}
	return d
}
