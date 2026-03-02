package config

import (
	"os"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App      *App
		Postgres *Postgres
		Redis    *Redis
		Token    *Token
		HTTP     *HTTP
		Admin    *Admin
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

	Redis struct {
		Addr     string
		Password string
	}

	Token struct {
		AccessDuration  string
		RefreshDuration string
		Secret          string
	}

	HTTP struct {
		Addr string
	}

	Admin struct {
		ShutdownToken   string
		ShutdownTimeout string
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

	redis := &Redis{
		Addr:     os.Getenv("REDIS_ADDR"),
		Password: os.Getenv("REDIS_PASSWORD"),
	}

	token := &Token{
		AccessDuration:  os.Getenv("ACCESS_TOKEN_DURATION"),
		RefreshDuration: os.Getenv("REFRESH_TOKEN_DURATION"),
		Secret:          os.Getenv("TOKEN_SECRET"),
	}

	httpCfg := &HTTP{
		Addr: os.Getenv("HTTP_ADDR"),
	}

	admin := &Admin{
		ShutdownToken:   os.Getenv("SHUTDOWN_TOKEN"),
		ShutdownTimeout: os.Getenv("SHUTDOWN_TIMEOUT"),
	}

	return &Container{
		app,
		postgres,
		redis,
		token,
		httpCfg,
		admin,
	}, nil
}
