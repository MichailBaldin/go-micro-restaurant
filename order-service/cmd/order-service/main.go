package main

import (
	"log/slog"
	"os"

	"order-service/config"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		slog.Error("error loading env variables", "error", err)
		os.Exit(1)
	}

	_ = cfg
}
