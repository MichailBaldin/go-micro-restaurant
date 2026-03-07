package main

import (
	"log/slog"
	"os"

	"kitchen-service/internal/config"
	"kitchen-service/pkg/logger"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("error loading env variables", "error", err)
		os.Exit(1)
	}

	logger.Set(cfg.App)
}
