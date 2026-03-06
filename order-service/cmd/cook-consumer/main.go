package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"order-service/internal/config"
	"order-service/internal/service/orders"
	"order-service/internal/storage"
	"order-service/internal/storage/postgres"
	"order-service/internal/storage/postgres/repository"
	"order-service/internal/storage/redis"
	"order-service/internal/storage/redis/cached"
	"order-service/internal/transport/kafka"
	"order-service/pkg/logger"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("error loading env variables", "error", err)
		os.Exit(1)
	}

	logger.Set(cfg.App)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.New(ctx, cfg.DB)
	if err != nil {
		slog.Error("error initializing database connection", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		slog.Error("error migrating database", "error", err)
		os.Exit(1)
	}

	cache, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		slog.Error("error initializing redis connection", "error", err)
		os.Exit(1)
	}
	defer cache.Close()

	orderRepo := buildOrderRepo(db, cache)
	svc := orders.New(orderRepo, nil, nil, nil)
	kcfg := kafka.NewConfig(cfg.Kafka.Brokers, cfg.Kafka.CookTasksTopic, cfg.Kafka.CookDoneTopic, cfg.Kafka.GroupID)
	consumer, err := kafka.NewCookDoneConsumer(slog.Default(), kcfg, svc)
	if err != nil {
		slog.Error("error initializing cook done consumer", "error", err)
		os.Exit(1)
	}
	defer consumer.Close()

	if err := consumer.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("cook done consumer stopped", "error", err)
		os.Exit(1)
	}
}

func buildOrderRepo(db *postgres.PostgresDB, cache storage.CacheRepository) storage.OrderRepository {
	pgOrders := repository.NewOrderRepository(db)
	return cached.NewOrderRepository(pgOrders, cache, 3*time.Second)
}
