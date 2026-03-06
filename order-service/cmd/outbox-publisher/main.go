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
	"order-service/internal/storage/postgres"
	"order-service/internal/storage/postgres/repository"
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

	outboxRepo := repository.NewOutboxRepository(db)
	kcfg := kafka.NewConfig(cfg.Kafka.Brokers, cfg.Kafka.CookTasksTopic, cfg.Kafka.CookDoneTopic, cfg.Kafka.GroupID)

	pub, err := kafka.NewOutboxPublisher(slog.Default(), kcfg, outboxRepo,
		kafka.WithPollInterval(500*time.Millisecond),
		kafka.WithBatchSize(200),
	)
	if err != nil {
		slog.Error("error initializing outbox publisher", "error", err)
		os.Exit(1)
	}
	defer pub.Close()

	if err := pub.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("outbox publisher stopped", "error", err)
		os.Exit(1)
	}
}
