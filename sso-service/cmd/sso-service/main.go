package main

import (
	"log/slog"
	"os"

	"sso-service/internal/config"
	"sso-service/pkg/logger"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("error loading env variables", "error", err)
		os.Exit(1)
	}

	logger.Set(cfg.App)

	slog.Info("Starting the application", "app", cfg.App.Name, "env", cfg.App.Env)
}
