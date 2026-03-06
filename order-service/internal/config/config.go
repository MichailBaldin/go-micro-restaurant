package config

import (
	"os"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App   *App
		HTTP  *HTTP
		Admin *Admin
		DB    *Postgres
		Redis *Redis
		Kafka *Kafka
	}

	App struct {
		Name          string
		Env           string
		DebugLevel    string
		RunMigrations bool
	}

	HTTP struct {
		Addr string
	}

	Admin struct {
		ShutdownToken   string
		ShutdownTimeout string
	}

	Postgres struct {
		Connection string
		Host       string
		Port       string
		User       string
		Password   string
		Name       string
	}

	Redis struct {
		Addr     string
		Password string
	}

	Kafka struct {
		Brokers        string
		CookTasksTopic string
		CookDoneTopic  string
		GroupID        string
	}
)

func New() (*Container, error) {
	if os.Getenv("ORDER_ENV") != "production" {
		_ = godotenv.Load()
	}

	app := &App{
		Name:          os.Getenv("ORDER_NAME"),
		Env:           os.Getenv("ORDER_ENV"),
		DebugLevel:    os.Getenv("ORDER_DEBUG_LEVEL"),
		RunMigrations: os.Getenv("RUN_MIGRATIONS") == "true",
	}

	httpCfg := &HTTP{
		Addr: os.Getenv("HTTP_ADDR"),
	}

	admin := &Admin{
		ShutdownToken:   os.Getenv("SHUTDOWN_TOKEN"),
		ShutdownTimeout: os.Getenv("SHUTDOWN_TIMEOUT"),
	}

	postgres := &Postgres{
		Connection: os.Getenv("POSTGRES_CONNECTION"),
		Host:       os.Getenv("POSTGRES_HOST"),
		Port:       os.Getenv("POSTGRES_PORT"),
		User:       os.Getenv("POSTGRES_USER"),
		Password:   os.Getenv("POSTGRES_PASSWORD"),
		Name:       os.Getenv("POSTGRES_NAME"),
	}

	redis := &Redis{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
	}

	kafka := &Kafka{
		Brokers:        os.Getenv("KAFKA_BROKERS"),
		CookTasksTopic: os.Getenv("KAFKA_COOK_TASKS_TOPIC"),
		CookDoneTopic:  os.Getenv("KAFKA_COOK_DONE_TOPIC"),
		GroupID:        os.Getenv("KAFKA_GROUP_ID"),
	}

	return &Container{
		App:   app,
		HTTP:  httpCfg,
		Admin: admin,
		DB:    postgres,
		Redis: redis,
		Kafka: kafka,
	}, nil
}
