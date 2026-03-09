package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"gateway-service/internal/clients"
	"gateway-service/internal/config"
	"gateway-service/internal/monitor"
	"gateway-service/internal/monitoring"
	"gateway-service/internal/paseto"
	"gateway-service/internal/proxy"
	"gateway-service/internal/transport/http/handlers"
	"gateway-service/internal/transport/http/router"
	"gateway-service/pkg/logger"

	_ "gateway-service/docs"
)

// @title				Restaurant Gateway API
// @version			1.0
// @description		External API gateway for the restaurant system.
//
// @license.name		MIT
// @license.url		https://opensource.org/licenses/MIT
//
// @BasePath		/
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	tokenSvc, err := paseto.New(cfg.Token.Secret)
	if err != nil {
		slog.Error("error initializing token service", "error", err)
		os.Exit(1)
	}

	ssoClient := clients.NewServiceClient(cfg.SSO.Name, cfg.SSO.BaseURL, cfg.SSO.HealthPath, cfg.SSO.ShutdownPath, cfg.Admin.ShutdownToken, cfg.Monitor.CheckTimeout)
	orderClient := clients.NewServiceClient(cfg.Order.Name, cfg.Order.BaseURL, cfg.Order.HealthPath, cfg.Order.ShutdownPath, cfg.Admin.ShutdownToken, cfg.Monitor.CheckTimeout)
	services := []*clients.ServiceClient{ssoClient, orderClient}

	mon := monitor.New(slog.Default(), services, cfg.Monitor.CheckInterval, cfg.Monitor.CheckTimeout, func(failedService string) {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Admin.ShutdownTimeout)
		defer cancel()
		for _, svc := range services {
			if err := svc.Shutdown(shutdownCtx); err != nil {
				slog.Error("downstream shutdown request failed", "service", svc.Name, "error", err)
			}
		}
		stop()
	})

	if err := mon.CheckAllOnStart(ctx); err != nil {
		slog.Error("restaurant is not ready", "error", err)
		os.Exit(1)
	}
	slog.Info("restaurant is ready")

	ssoProxy, err := proxy.NewReverseProxy(cfg.SSO.BaseURL, "/api/v1/sso")
	if err != nil {
		slog.Error("error initializing sso proxy", "error", err)
		os.Exit(1)
	}
	orderProxy, err := proxy.NewReverseProxy(cfg.Order.BaseURL, "/api/v1/order")
	if err != nil {
		slog.Error("error initializing order proxy", "error", err)
		os.Exit(1)
	}

	metrics := monitoring.New()

	shutdownCh := make(chan struct{}, 1)
	adminHandler := handlers.NewAdminHandler(cfg.Admin.ShutdownToken, func() {
		select {
		case shutdownCh <- struct{}{}:
		default:
		}
	})

	r, err := router.NewRouter(cfg, slog.Default(), tokenSvc, handlers.NewHealthHandler(services, cfg.Monitor.CheckTimeout), adminHandler, ssoProxy, orderProxy, metrics)
	if err != nil {
		slog.Error("error initializing router", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{Addr: cfg.HTTP.Addr, Handler: r.Engine}
	srvErrCh := make(chan error, 1)
	go func() {
		slog.Info("starting the http server", "listen_address", cfg.HTTP.Addr)
		srvErrCh <- srv.ListenAndServe()
	}()
	go mon.Run(ctx)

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

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Admin.ShutdownTimeout)
	defer cancel()

	for _, svc := range services {
		if err := svc.Shutdown(shutdownCtx); err != nil {
			slog.Error("downstream shutdown request failed", "service", svc.Name, "error", err)
		}
	}
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown error", "error", err)
	}
	slog.Info("shutdown complete")
}
