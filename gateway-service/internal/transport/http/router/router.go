package router

import (
	"log/slog"
	"net/http/httputil"

	"gateway-service/internal/auth"
	"gateway-service/internal/config"
	"gateway-service/internal/transport/http/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	sloggin "github.com/samber/slog-gin"
)

type Router struct {
	*gin.Engine
}

func NewRouter(cfg *config.Container, logger *slog.Logger, tokenSvc auth.TokenService, healthHandler *handlers.HealthHandler, adminHandler *handlers.AdminHandler, ssoProxy, orderProxy *httputil.ReverseProxy) (*Router, error) {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	corsCfg := cors.DefaultConfig()
	corsCfg.AllowAllOrigins = true
	corsCfg.AddAllowHeaders("Authorization", "Content-Type", "X-Request-ID", "X-Shutdown-Token")

	r := gin.New()
	r.Use(sloggin.New(logger), gin.Recovery(), cors.New(corsCfg), requestIDMiddleware())

	r.GET("/healthz", healthHandler.Check)
	r.POST("/admin/shutdown", adminHandler.Shutdown)

	// SSO passthrough.
	r.Any("/v1/auth/*path", gin.WrapH(ssoProxy))
	r.Any("/v1/users", gin.WrapH(ssoProxy))
	r.Any("/v1/users/*path", gin.WrapH(ssoProxy))

	// Public order endpoint.
	r.Any("/menu", gin.WrapH(orderProxy))

	order := r.Group("/")
	order.Use(orderAuthBridge(tokenSvc), proxyErrorMiddleware())
	{
		order.Any("/orders", gin.WrapH(orderProxy))
		order.Any("/orders/*path", gin.WrapH(orderProxy))
		order.Any("/admin/menus", gin.WrapH(orderProxy))
		order.Any("/admin/menus/*path", gin.WrapH(orderProxy))
		order.Any("/admin/items", gin.WrapH(orderProxy))
		order.Any("/admin/items/*path", gin.WrapH(orderProxy))
	}

	return &Router{Engine: r}, nil
}
