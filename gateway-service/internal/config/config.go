package config

import (
	"os"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App *App
	}

	App struct {
		Name       string
		Env        string
		DebugLevel string
	}
)

func New() (*Container, error) {
	if os.Getenv("GATEWAY_ENV") != "production" {
		_ = godotenv.Load()
	}

	app := &App{
		Name:       os.Getenv("GATEWAY_NAME"),
		Env:        os.Getenv("GATEWAY_ENV"),
		DebugLevel: os.Getenv("GATEWAY_DEBUG_LEVEL"),
	}

	return &Container{
		App: app,
	}, nil
}
