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

	_ "order-service/docs"
	"order-service/internal/config"
	"order-service/internal/monitoring"
	"order-service/internal/service/items"
	"order-service/internal/service/menu"
	"order-service/internal/service/orders"
	"order-service/internal/storage"
	"order-service/internal/storage/postgres"
	"order-service/internal/storage/postgres/repository"
	"order-service/internal/storage/redis"
	"order-service/internal/storage/redis/cached"
	"order-service/internal/transport/http/handlers"
	"order-service/internal/transport/http/router"
	"order-service/pkg/logger"
)

// @title				Restaurant Order API
// @version			1.0
// @description		Menu, item and order management service for the restaurant system.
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
// @description		Gateway injects X-User-ID and X-User-Role after validating the bearer token.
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

	db, err := postgres.New(ctx, cfg.DB)
	if err != nil {
		slog.Info("error initializing database connection", "error", err)
		os.Exit(1)
	}

	slog.Info("successfully connected to the database", "db", cfg.DB.Connection)

	if cfg.App.RunMigrations {
		err = db.Migrate()
		if err != nil {
			slog.Error("error migrating database", "error", err)
			os.Exit(1)
		}
		slog.Info("successfully migrated the database")
	}

	cache, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		slog.Error("error initializing redis connection", "error", err)
		os.Exit(1)
	}

	repos := newRepoDI(db, cache)
	services := newServiceDI(repos)

	menuHandler := handlers.NewMenuHandler(services.Menu)
	orderHandler := handlers.NewOrderHandler(services.Orders)
	itemHandler := handlers.NewItemHandler(services.Items)
	healthHandler := handlers.NewHealthHandler(db, cache)
	metrics := monitoring.New()

	shutdownCh := make(chan struct{}, 1)
	adminHandler := handlers.NewAdminHandler(cfg.Admin.ShutdownToken, func() {
		select {
		case shutdownCh <- struct{}{}:
		default:
		}
	})

	r, err := router.NewRouter(cfg, slog.Default(), menuHandler, orderHandler, itemHandler, healthHandler, adminHandler, metrics)
	if err != nil {
		slog.Error("error initializing router", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:    cfg.HTTP.Addr,
		Handler: r.Engine,
	}
	srvErrCh := make(chan error, 1)
	go func() {
		slog.Info("starting the http server", "listen_address", cfg.HTTP.Addr)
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
	stop()

	slog.Info("shutdown complete")
}

type repoDI struct {
	MenuRead   storage.MenuReadRepository
	Menu       storage.MenuRepository
	MenuItem   storage.MenuItemRepository
	Items      storage.ItemRepository
	Orders     storage.OrderRepository
	Categories storage.ItemCategoryRepository
}

func newRepoDI(db *postgres.PostgresDB, cache storage.CacheRepository) *repoDI {
	pgMenuRead := repository.NewMenuReadRepository(db)
	pgMenu := repository.NewMenuRepository(db)
	pgMenuItem := repository.NewMenuItemRepository(db)
	pgItems := repository.NewItemRepository(db)
	pgOrders := repository.NewOrderRepository(db)
	pgCategories := repository.NewItemCategoryRepository(db)

	return &repoDI{
		MenuRead:   cached.NewMenuReadRepository(pgMenuRead, cache, 1*time.Minute),
		Menu:       cached.NewMenuRepository(pgMenu, cache),
		MenuItem:   cached.NewMenuItemRepository(pgMenuItem, cache),
		Items:      cached.NewItemRepository(pgItems, cache, 30*time.Minute),
		Orders:     cached.NewOrderRepository(pgOrders, cache, 3*time.Second),
		Categories: pgCategories,
	}
}

type serviceDI struct {
	Menu   *menu.Service
	Orders *orders.Service
	Items  *items.Service
}

func newServiceDI(repos *repoDI) *serviceDI {
	return &serviceDI{
		Menu:   menu.New(repos.MenuRead, repos.Menu, repos.MenuItem),
		Orders: orders.New(repos.Orders, repos.Menu, repos.MenuItem, repos.Items),
		Items:  items.New(repos.Items, repos.Categories),
	}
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
