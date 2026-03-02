package repository

import (
	"context"

	"sso-service/internal/config"
	"sso-service/internal/infra/repository/postgres"
	"sso-service/internal/infra/repository/redis"
	"sso-service/internal/service"
)

func NewUserRepository(db *postgres.PostgresDB) service.UserRepository {
	return postgres.NewUserRepository(db)
}

func NewCacheRepository(ctx context.Context, cfg *config.Redis) (service.CacheRepository, error) {
	return redis.New(ctx, cfg)
}

func NewRefreshRepository(cache service.CacheRepository) service.RefreshRepository {
	return redis.NewRefreshTokenRepository(cache)
}
