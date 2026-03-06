package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"sso-service/internal/domain"
	"sso-service/internal/service"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RefreshTokenRepository struct {
	cache service.CacheRepository
}

func NewRefreshTokenRepository(cache service.CacheRepository) service.RefreshRepository {
	return &RefreshTokenRepository{cache: cache}
}

func (rtr *RefreshTokenRepository) Save(ctx context.Context, tokenID uuid.UUID, userID uint64, ttl time.Duration) error {
	key := refreshKey(tokenID)
	return rtr.cache.Set(ctx, key, []byte(strconv.FormatUint(userID, 10)), ttl)
}

func (rtr *RefreshTokenRepository) GetUserID(ctx context.Context, tokenID uuid.UUID) (uint64, error) {
	key := refreshKey(tokenID)

	b, err := rtr.cache.Get(ctx, key)
	if err != nil {
		if err == redis.Nil {
			return 0, domain.ErrRefreshNotFound
		}
		return 0, domain.ErrInternal
	}

	id, convErr := strconv.ParseUint(string(b), 10, 64)
	if convErr != nil {
		return 0, domain.ErrInvalidToken
	}

	return id, nil
}

func (rtr *RefreshTokenRepository) Delete(ctx context.Context, tokenID uuid.UUID) error {
	return rtr.cache.Delete(ctx, refreshKey(tokenID))
}

func refreshKey(tokenID uuid.UUID) string {
	return fmt.Sprintf("refresh:%s", tokenID.String())
}
