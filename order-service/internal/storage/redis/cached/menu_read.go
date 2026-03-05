package cached

import (
	"context"
	"encoding/json"
	"time"

	"order-service/internal/domain"
	"order-service/internal/storage"
)

type MenuReadRepository struct {
	next  storage.MenuReadRepository
	cache storage.CacheRepository
	ttl   time.Duration
}

func NewMenuReadRepository(next storage.MenuReadRepository, cache storage.CacheRepository, ttl time.Duration) *MenuReadRepository {
	if ttl <= 0 {
		ttl = time.Minute
	}
	return &MenuReadRepository{
		next:  next,
		cache: cache,
		ttl:   ttl,
	}
}

func (mr *MenuReadRepository) GetActiveMenuAggregate(ctx context.Context, kind domain.MenuKind, subkind string) (*storage.MenuAggregate, error) {
	if mr.cache != nil {
		key := menuActiveKey(kind, subkind)
		if b, err := mr.cache.Get(ctx, key); err == nil && len(b) > 0 {
			var agg storage.MenuAggregate
			if err := json.Unmarshal(b, &agg); err == nil {
				return &agg, nil
			}
		}
	}

	agg, err := mr.next.GetActiveMenuAggregate(ctx, kind, subkind)
	if err != nil {
		return nil, err
	}

	if mr.cache != nil {
		if b, err := json.Marshal(agg); err == nil {
			_ = mr.cache.Set(ctx, menuActiveKey(kind, subkind), b, mr.ttl)
		}
	}
	return agg, nil
}
