package router

import (
	"log/slog"

	"gateway-service/internal/config"

	"github.com/gin-gonic/gin"
)

type Router struct {
	*gin.Engine
}

func NewRouter(cfg *config.Container, logger *slog.Logger) (*Router, error) {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	return &Router{Engine: r}, nil
}
