package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App *App
	}

	App struct {
		Name          string
		Env           string
		DebugLevel    string
		RunMigrations bool
		Workers       int
	}
)

func New() (*Container, error) {
	if os.Getenv("KITCHEN_ENV") != "production" {
		_ = godotenv.Load()
	}

	workers := 4
	if raw := os.Getenv("KITCHEN_WORKERS"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			workers = n
		}
	}

	return &Container{
		App: &App{
			Name:          os.Getenv("KITCHEN_NAME"),
			Env:           os.Getenv("KITCHEN_ENV"),
			DebugLevel:    os.Getenv("KITCHEN_DEBUG_LEVEL"),
			RunMigrations: os.Getenv("RUN_MIGRATIONS") == "true",
			Workers:       workers,
		},
	}, nil
}
