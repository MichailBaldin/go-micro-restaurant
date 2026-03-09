package router

import (
	"log/slog"
	"net/http/httputil"

	"gateway-service/internal/auth"
	"gateway-service/internal/config"
	"gateway-service/internal/monitoring"
	"gateway-service/internal/transport/http/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Router struct {
	*gin.Engine
}

func NewRouter(
	cfg *config.Container,
	logger *slog.Logger,
	tokenSvc auth.TokenService,
	healthHandler *handlers.HealthHandler,
	adminHandler *handlers.AdminHandler,
	ssoProxy,
	orderProxy *httputil.ReverseProxy,
	metrics *monitoring.Metrics,
) (*Router, error) {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	corsCfg := cors.DefaultConfig()
	corsCfg.AllowAllOrigins = true
	corsCfg.AddAllowHeaders(
		"Authorization",
		"Content-Type",
		"X-Request-ID",
		"X-Shutdown-Token",
	)

	r := gin.New()
	r.Use(
		gin.Recovery(),
		cors.New(corsCfg),
		requestIDMiddleware(),
		metrics.Middleware(),
		accessLogMiddleware(logger),
	)

	r.GET("/healthz", healthHandler.Check)
	r.GET("/metrics", gin.WrapH(metrics.Handler()))
	r.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.POST("/admin/shutdown", adminHandler.Shutdown)

	sso := r.Group("/api/v1/sso")
	{
		sso.Any("/v1/auth", gin.WrapH(ssoProxy))
		sso.Any("/v1/auth/*path", gin.WrapH(ssoProxy))

		sso.Any("/v1/users", gin.WrapH(ssoProxy))
		sso.Any("/v1/users/*path", gin.WrapH(ssoProxy))
	}

	r.Any("/api/v1/order/menu", gin.WrapH(orderProxy))

	order := r.Group("/api/v1/order")
	order.Use(orderAuthBridge(tokenSvc))
	{
		order.Any("/orders", gin.WrapH(orderProxy))
		order.Any("/orders/*path", gin.WrapH(orderProxy))

		order.Any("/admin/menus", gin.WrapH(orderProxy))
		order.Any("/admin/menus/*path", gin.WrapH(orderProxy))

		order.Any("/admin/items", gin.WrapH(orderProxy))
		order.Any("/admin/items/*path", gin.WrapH(orderProxy))
	}

	return &Router{
		Engine: r,
	}, nil
}
