package config

import (
	"os"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App *App
		Db  *Postgres
	}

	App struct {
		Name       string
		Env        string
		DebugLevel string
	}

	Postgres struct {
		Connection string
		Host       string
		Port       string
		User       string
		Password   string
		Name       string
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

	postgres := &Postgres{
		Connection: os.Getenv("POSTGRES_CONNECTION"),
		Host:       os.Getenv("POSTGRES_HOST"),
		Port:       os.Getenv("POSTGRES_PORT"),
		User:       os.Getenv("POSTGRES_USER"),
		Password:   os.Getenv("POSTGRES_PASSWORD"),
		Name:       os.Getenv("POSTGRES_NAME"),
	}

	return &Container{
		App: app,
		Db:  postgres,
	}, nil
}
