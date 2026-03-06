package handlers

import (
	"context"
	"net/http"
	"time"

	"order-service/internal/storage"
	"order-service/internal/storage/postgres"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	db    *postgres.PostgresDB
	cache storage.CacheRepository
}

func NewHealthHandler(db *postgres.PostgresDB, cache storage.CacheRepository) *HealthHandler {
	return &HealthHandler{db: db, cache: cache}
}

func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), time.Second)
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

func pingCache(ctx context.Context, cache storage.CacheRepository) error {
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
