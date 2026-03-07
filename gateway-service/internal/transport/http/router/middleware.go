package router

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gateway-service/internal/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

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

func orderAuthBridge(tokenSvc auth.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header is empty",
			})
			return
		}

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "authorization header is invalid",
			})
			return
		}

		payload, err := tokenSvc.VerifyAccessToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
			})
			return
		}

		c.Request.Header.Set("X-User-ID", strconv.FormatUint(payload.UserID, 10))
		c.Request.Header.Set("X-User-Role", string(payload.Role))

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
