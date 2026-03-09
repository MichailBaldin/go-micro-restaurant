package router

import (
	"log/slog"

	"order-service/internal/config"
	"order-service/internal/monitoring"
	"order-service/internal/transport/http/handlers"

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
	menuHandler *handlers.MenuHandler,
	orderHandler *handlers.OrderHandler,
	itemHandler *handlers.ItemHandler,
	healthHandler *handlers.HealthHandler,
	adminHandler *handlers.AdminHandler,
	metrics *monitoring.Metrics,
) (*Router, error) {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	corsCfg := cors.DefaultConfig()
	corsCfg.AllowAllOrigins = true
	corsCfg.AddAllowHeaders("X-User-ID", "X-User-Role", "X-Shutdown-Token", "X-Request-ID")

	r := gin.New()
	r.Use(
		gin.Recovery(),
		cors.New(corsCfg),
		requestIDMiddleware(),
		metrics.Middleware(),
		accessLogMiddleware(logger),
	)

	if healthHandler != nil {
		r.GET("/healthz", healthHandler.Check)
	}
	r.GET("/metrics", gin.WrapH(metrics.Handler()))
	r.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	if adminHandler != nil {
		r.POST("/admin/shutdown", adminHandler.Shutdown)
	}
	if menuHandler != nil {
		r.GET("/menu", menuHandler.GetActive)
	}

	auth := r.Group("/")
	auth.Use(authMiddleware())
	{
		if orderHandler != nil {
			auth.POST("/orders", orderHandler.Create)
			auth.GET("/orders/:id", orderHandler.Get)
			auth.GET("/orders", orderHandler.ListMy)
		}

		admin := auth.Group("/admin")
		{
			if menuHandler != nil {
				admin.GET("/menus", menuHandler.List)
				admin.GET("/menus/:id", menuHandler.GetByID)
				admin.POST("/menus", menuHandler.Create)
				admin.PATCH("/menus/:id", menuHandler.Update)
				admin.POST("/menus/:id/activate", menuHandler.Activate)
				admin.PUT("/menus/:menu_id/items/:item_id", menuHandler.UpsertItem)
			}
			if itemHandler != nil {
				admin.GET("/items", itemHandler.List)
				admin.POST("/items", itemHandler.Create)
				admin.PATCH("/items/:id", itemHandler.Update)
			}
		}
	}

	return &Router{
		Engine: r,
	}, nil
}
