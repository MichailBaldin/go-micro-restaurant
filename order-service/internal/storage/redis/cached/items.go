package cached

import (
	"context"
	"encoding/json"
	"time"

	"order-service/internal/domain"
	"order-service/internal/storage"
)

type ItemRepository struct {
	next  storage.ItemRepository
	cache storage.CacheRepository
	ttl   time.Duration
}

func NewItemRepository(next storage.ItemRepository, cache storage.CacheRepository, ttl time.Duration) *ItemRepository {
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	return &ItemRepository{
		next:  next,
		cache: cache,
		ttl:   ttl,
	}
}

func (ir *ItemRepository) Create(ctx context.Context, item *domain.Item) error {
	if err := ir.next.Create(ctx, item); err != nil {
		return err
	}
	if ir.cache != nil && item != nil && item.ID != 0 {
		_ = ir.cache.Delete(ctx, itemKey(item.ID))
	}
	return nil
}

func (ir *ItemRepository) GetByID(ctx context.Context, id uint64) (*domain.Item, error) {
	if ir.cache != nil {
		if b, err := ir.cache.Get(ctx, itemKey(id)); err == nil && len(b) > 0 {
			var item domain.Item
			if err := json.Unmarshal(b, &item); err == nil {
				return &item, nil
			}
		}
	}

	item, err := ir.next.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if ir.cache != nil && item != nil {
		if b, err := json.Marshal(item); err == nil {
			_ = ir.cache.Set(ctx, itemKey(id), b, ir.ttl)
		}
	}

	return item, nil
}

func (ir *ItemRepository) Update(ctx context.Context, item *domain.Item) error {
	if err := ir.next.Update(ctx, item); err != nil {
		return err
	}
	if ir.cache != nil && item != nil && item.ID != 0 {
		_ = ir.cache.Delete(ctx, itemKey(item.ID))
	}
	return nil
}

func (ir *ItemRepository) List(ctx context.Context, offset, limit int) ([]domain.Item, error) {
	return ir.next.List(ctx, offset, limit)
}
