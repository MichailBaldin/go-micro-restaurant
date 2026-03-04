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
	if os.Getenv("ORDER_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			return nil, err
		}
	}

	app := &App{
		Name:       os.Getenv("ORDER_NAME"),
		Env:        os.Getenv("ORDER_ENV"),
		DebugLevel: os.Getenv("ORDER_DEBUG_LEVEL"),
	}

	return &Container{
		App: app,
	}, nil
}
