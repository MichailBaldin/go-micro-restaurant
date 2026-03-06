package router

import (
	"strconv"
	"strings"

	"order-service/internal/service"
	"order-service/internal/transport/http/handlers"

	"github.com/gin-gonic/gin"
)

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := strings.TrimSpace(c.GetHeader("X-User-ID"))
		role := strings.TrimSpace(strings.ToLower(c.GetHeader("X-User-Role")))
		if idStr == "" || role == "" {
			handlers.AbortWithError(c, service.ErrUnauthorized)
			return
		}

		id, err := strconv.ParseUint(idStr, 10, 64)
		if err != nil || id == 0 {
			handlers.AbortWithError(c, service.ErrUnauthorized)
			return
		}

		c.Set(handlers.ContextAuthUserIDKey, id)
		c.Set(handlers.ContextAuthRoleKey, role)
		c.Next()
	}
}
