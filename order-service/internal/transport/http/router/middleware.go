package router

import (
	"log/slog"
	"strconv"
	"strings"
	"time"

	"order-service/internal/service"
	"order-service/internal/transport/http/handlers"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

func accessLogMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		path := c.Request.URL.Path
		if isProbePath(path) {
			return
		}

		status := c.Writer.Status()
		latency := time.Since(start)

		attrs := []any{
			"request.id", c.GetString(RequestIDHeader),
			"request.method", c.Request.Method,
			"request.host", c.Request.Host,
			"request.path", path,
			"request.query", c.Request.URL.RawQuery,
			"request.ip", c.ClientIP(),
			"request.user_agent", c.Request.UserAgent(),
			"response.status", status,
			"response.latency", latency.String(),
		}

		switch {
		case status >= 500:
			logger.Error("HTTP request completed", attrs...)
		case status >= 400:
			logger.Warn("HTTP request completed", attrs...)
		default:
			logger.Info("HTTP request completed", attrs...)
		}
	}
}

func isProbePath(path string) bool {
	switch path {
	case "/healthz", "/livez", "/readyz", "/metrics":
		return true
	default:
		return false
	}
}

const RequestIDHeader = "X-Request-ID"

func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader(RequestIDHeader))
		if requestID == "" {
			requestID = uuid.NewString()
		}

		c.Set(RequestIDHeader, requestID)
		c.Writer.Header().Set(RequestIDHeader, requestID)
		c.Request.Header.Set(RequestIDHeader, requestID)

		c.Next()
	}
}
