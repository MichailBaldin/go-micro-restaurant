package router

import (
	"net/http"
	"strconv"
	"strings"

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

func proxyErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if v := c.Request.Header.Get("X-Gateway-Proxy-Error"); v != "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": v})
			return
		}
		c.Next()
	}
}

func orderAuthBridge(tokenSvc auth.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header is empty"})
			return
		}
		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization header is invalid"})
			return
		}
		payload, err := tokenSvc.VerifyAccessToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Request.Header.Set("X-User-ID", strconv.FormatUint(payload.UserID, 10))
		c.Request.Header.Set("X-User-Role", string(payload.Role))
		c.Next()
	}
}
