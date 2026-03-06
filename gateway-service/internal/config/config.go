package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type (
	Container struct {
		App     *App
		HTTP    *HTTP
		Admin   *Admin
		SSO     *Service
		Order   *Service
		Token   *Token
		Monitor *Monitor
	}

	App struct {
		Name string
		Env  string
	}

	HTTP struct {
		Addr string
	}

	Admin struct {
		ShutdownToken   string
		ShutdownTimeout time.Duration
	}

	Service struct {
		Name         string
		BaseURL      string
		HealthPath   string
		ShutdownPath string
	}

	Token struct {
		Secret string
	}

	Monitor struct {
		CheckInterval time.Duration
		CheckTimeout  time.Duration
	}
)

func New() (*Container, error) {
	if os.Getenv("GATEWAY_ENV") != "production" {
		_ = godotenv.Load()
	}

	return &Container{
		App: &App{
			Name: envOr("GATEWAY_NAME", "api-gateway"),
			Env:  envOr("GATEWAY_ENV", "development"),
		},
		HTTP: &HTTP{Addr: envOr("HTTP_ADDR", ":8080")},
		Admin: &Admin{
			ShutdownToken:   os.Getenv("SHUTDOWN_TOKEN"),
			ShutdownTimeout: mustDuration(os.Getenv("SHUTDOWN_TIMEOUT"), 10*time.Second),
		},
		SSO: &Service{
			Name:         "sso-service",
			BaseURL:      envOr("SSO_BASE_URL", "http://localhost:8081"),
			HealthPath:   "/healthz",
			ShutdownPath: "/v1/admin/shutdown",
		},
		Order: &Service{
			Name:         "order-service",
			BaseURL:      envOr("ORDER_BASE_URL", "http://localhost:8082"),
			HealthPath:   "/healthz",
			ShutdownPath: "/admin/shutdown",
		},
		Token: &Token{Secret: os.Getenv("TOKEN_SECRET")},
		Monitor: &Monitor{
			CheckInterval: mustDuration(os.Getenv("MONITOR_CHECK_INTERVAL"), 5*time.Second),
			CheckTimeout:  mustDuration(os.Getenv("MONITOR_CHECK_TIMEOUT"), 1500*time.Millisecond),
		},
	}, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func mustDuration(v string, def time.Duration) time.Duration {
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}
