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
		Name string
		Env  string
	}
)

func New() (*Container, error) {
	if os.Getenv("SSO_ENV") == "production" {
		if err := godotenv.Load(); err != nil {
			return nil, err
		}
	}

	app := &App{
		Name: os.Getenv("SSO_NAME"),
		Env:  os.Getenv("SSO_ENV"),
	}

	return &Container{
		app,
	}, nil
}
