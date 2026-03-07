package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App   *App
		DB    *Postgres
		Kafka *Kafka
	}

	App struct {
		Name          string
		Env           string
		DebugLevel    string
		RunMigrations bool
		Workers       int
		HTTPAddr      string
	}

	Postgres struct {
		Connection string
		Host       string
		Port       string
		User       string
		Password   string
		Name       string
	}

	Kafka struct {
		Brokers        string
		CookTasksTopic string
		CookDoneTopic  string
		GroupID        string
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
			HTTPAddr:      os.Getenv("KITCHEN_HTTP_ADDR"),
		},

		DB: &Postgres{
			Connection: os.Getenv("POSTGRES_CONNECTION"),
			Host:       os.Getenv("POSTGRES_HOST"),
			Port:       os.Getenv("POSTGRES_PORT"),
			User:       os.Getenv("POSTGRES_USER"),
			Password:   os.Getenv("POSTGRES_PASSWORD"),
			Name:       os.Getenv("POSTGRES_NAME"),
		},

		Kafka: &Kafka{
			Brokers:        os.Getenv("KAFKA_BROKERS"),
			CookTasksTopic: os.Getenv("KAFKA_COOK_TASKS_TOPIC"),
			CookDoneTopic:  os.Getenv("KAFKA_COOK_DONE_TOPIC"),
			GroupID:        os.Getenv("KAFKA_GROUP_ID"),
		},
	}, nil
}
