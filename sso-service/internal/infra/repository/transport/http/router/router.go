package router

import (
	"log/slog"

	"sso-service/internal/auth"
	"sso-service/internal/config"
	"sso-service/internal/infra/repository/transport/http/handlers"
	"sso-service/internal/monitoring"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Router struct {
	*gin.Engine
}

func NewRouter(
	cfg *config.Container,
	logger *slog.Logger,
	token auth.TokenService,
	userHandler *handlers.UserHandler,
	authHandler *handlers.AuthHandler,
	healthHandler *handlers.HealthHandler,
	adminHandler *handlers.AdminHandler,
	metrics *monitoring.Metrics,
) (*Router, error) {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ginConfig := cors.DefaultConfig()
	ginConfig.AllowAllOrigins = true
	ginConfig.AddAllowHeaders("Authorization", "X-Request-ID", "X-Shutdown-Token")

	router := gin.New()
	router.Use(
		gin.Recovery(),
		cors.New(ginConfig),
		requestIDMiddleware(),
		metrics.Middleware(),
		accessLogMiddleware(logger),
	)

	if healthHandler != nil {
		router.GET("/healthz", healthHandler.Check)
	}

	router.GET("/metrics", gin.WrapH(metrics.Handler()))

	v, ok := binding.Validator.Engine().(*validator.Validate)
	if ok {
		if err := v.RegisterValidation("user_role", handlers.UserRoleValidator); err != nil {
			return nil, err
		}
	}

	router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := router.Group("/v1")
	{
		if adminHandler != nil {
			adm := v1.Group("/admin")
			adm.POST("/shutdown", adminHandler.Shutdown)
		}

		a := v1.Group("/auth")
		{
			a.POST("/register", authHandler.Register)
			a.POST("/login", authHandler.Login)
			a.POST("/refresh", authHandler.Refresh)
		}

		users := v1.Group("/users")
		users.Use(authMiddleware(token))
		{
			users.GET("/", userHandler.ListUsers)
			users.GET("/:id", userHandler.GetUser)
			users.PATCH("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}

	return &Router{
		Engine: router,
	}, nil
}

func (r *Router) Serve(listenAddr string) error {
	return r.Run(listenAddr)
}
