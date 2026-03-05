package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"order-service/internal/config"
	"order-service/internal/storage"
	"order-service/internal/storage/postgres"
	"order-service/internal/storage/postgres/repository"
	"order-service/internal/storage/redis"
	"order-service/internal/storage/redis/cached"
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

	cache, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		slog.Error("error initializing redis connection", "error", err)
		os.Exit(1)
	}
	defer cache.Close()

	deps := newDI(db, cache)

	_ = deps
}

type di struct {
	MenuRead storage.MenuReadRepository
	Menu     storage.MenuRepository
	MenuItem storage.MenuItemRepository
	Items    storage.ItemRepository
	Orders   storage.OrderRepository
}

func newDI(db *postgres.PostgresDB, cache storage.CacheRepository) *di {
	pgMenuRead := repository.NewMenuReadRepository(db)
	pgMenu := repository.NewMenuRepository(db)
	pgMenuItem := repository.NewMenuItemRepository(db)
	pgItems := repository.NewItemRepository(db)
	pgOrders := repository.NewOrderRepository(db)

	return &di{
		MenuRead: cached.NewMenuReadRepository(pgMenuRead, cache, 1*time.Minute),
		Menu:     cached.NewMenuRepository(pgMenu, cache),
		MenuItem: cached.NewMenuItemRepository(pgMenuItem, cache),
		Items:    cached.NewItemRepository(pgItems, cache, 30*time.Minute),
		Orders:   cached.NewOrderRepository(pgOrders, cache, 3*time.Second),
	}
}
