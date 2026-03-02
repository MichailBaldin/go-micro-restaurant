package handlers

import (
	"context"
	"net/http"
	"time"

	"sso-service/internal/infra/repository/postgres"
	"sso-service/internal/service"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	db    *postgres.PostgresDB
	cache service.CacheRepository
}

func NewHealthHandler(db *postgres.PostgresDB, cache service.CacheRepository) *HealthHandler {
	return &HealthHandler{db: db, cache: cache}
}

func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 1*time.Second)
	defer cancel()

	dbErr := h.db.Ping(ctx)
	cacheErr := pingCache(ctx, h.cache)

	if dbErr != nil || cacheErr != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "degraded",
			"db":     errString(dbErr),
			"cache":  errString(cacheErr),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type cachePinger interface {
	Ping(ctx context.Context) error
}

func pingCache(ctx context.Context, cache service.CacheRepository) error {
	if p, ok := cache.(cachePinger); ok {
		return p.Ping(ctx)
	}
	return nil
}

func errString(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
