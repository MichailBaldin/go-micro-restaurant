package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"kitchen-service/internal/config"
	"kitchen-service/internal/service"
	"kitchen-service/internal/storage/postgres"
	"kitchen-service/internal/storage/postgres/repository"
	"kitchen-service/internal/transport/kafka"
	"kitchen-service/pkg/logger"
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

	if cfg.App.RunMigrations {
		if err := db.Migrate(); err != nil {
			slog.Error("error running migrations", "error", err)
			os.Exit(1)
		}
	}

	kcfg := kafka.NewConfig(cfg.Kafka.Brokers, cfg.Kafka.CookTasksTopic, cfg.Kafka.CookDoneTopic, cfg.Kafka.GroupID)
	producer, err := kafka.NewDoneProducer(kcfg)
	if err != nil {
		slog.Error("error initializing done producer", "error", err)
		os.Exit(1)
	}
	defer producer.Close()

	repo := repository.NewCookTaskRepository(db)
	svc := service.New(repo, producer)

	consumer, err := kafka.NewCookTaskConsumer(slog.Default(), kcfg, cfg.App.Workers, svc)
	if err != nil {
		slog.Error("error initializing cook task consumer", "error", err)
		os.Exit(1)
	}
	defer consumer.Close()

	if err := consumer.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("cook task consumer stopped", "error", err)
		os.Exit(1)
	}
}
