package config

import (
	"os"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App      *App
		Postgres *Postgres
	}

	App struct {
		Name string
		Env  string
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
	if os.Getenv("SSO_ENV") != "production" {
		if err := godotenv.Load(); err != nil {
			return nil, err
		}
	}

	app := &App{
		Name: os.Getenv("SSO_NAME"),
		Env:  os.Getenv("SSO_ENV"),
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
		app,
		postgres,
	}, nil
}
