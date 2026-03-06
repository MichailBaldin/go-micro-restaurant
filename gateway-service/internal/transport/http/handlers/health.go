package handlers

import (
	"context"
	"net/http"
	"time"

	"gateway-service/internal/clients"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	services []*clients.ServiceClient
	timeout  time.Duration
}

func NewHealthHandler(services []*clients.ServiceClient, timeout time.Duration) *HealthHandler {
	return &HealthHandler{services: services, timeout: timeout}
}

func (h *HealthHandler) Check(c *gin.Context) {
	result := gin.H{"status": "ok"}
	degraded := false

	for _, svc := range h.services {
		ctx, cancel := context.WithTimeout(c.Request.Context(), h.timeout)
		err := svc.Health(ctx)
		cancel()
		if err != nil {
			degraded = true
			result[svc.Name] = err.Error()
		} else {
			result[svc.Name] = "ok"
		}
	}

	if degraded {
		result["status"] = "degraded"
		c.JSON(http.StatusServiceUnavailable, result)
		return
	}
	c.JSON(http.StatusOK, result)
}
