package router

import (
	"sso-service/internal/auth"
	"sso-service/internal/infra/repository/transport/http/handlers"

	"github.com/gin-gonic/gin"
)

func authMiddleware(ts auth.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		payload, err := handlers.ParseAndValidateAuthorization(authHeader, ts)
		if err != nil {
			handlers.AbortWithError(c, err)
			return
		}
		c.Set(handlers.ContextAuthPayloadKey, payload)
		c.Next()
	}
}
