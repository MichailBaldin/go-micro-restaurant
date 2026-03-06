package cached

import (
	"context"
	"encoding/json"
	"time"

	"order-service/internal/domain"
	"order-service/internal/storage"
)

type OrderRepository struct {
	next  storage.OrderRepository
	cache storage.CacheRepository
	ttl   time.Duration
}

func NewOrderRepository(next storage.OrderRepository, cache storage.CacheRepository, ttl time.Duration) *OrderRepository {
	if ttl <= 0 {
		ttl = 3 * time.Second
	}
	return &OrderRepository{
		next:  next,
		cache: cache,
		ttl:   ttl,
	}
}

func (or *OrderRepository) CreateWithItems(ctx context.Context, order *domain.Order) (*domain.Order, error) {
	created, err := or.next.CreateWithItems(ctx, order)
	if err != nil {
		return nil, err
	}
	if or.cache != nil && created != nil && created.ID != 0 {
		if b, err := json.Marshal(created); err == nil {
			_ = or.cache.Set(ctx, orderKey(created.ID), b, or.ttl)
		}
	}
	return created, nil
}

func (or *OrderRepository) GetByIDWithItems(ctx context.Context, id uint64) (*domain.Order, error) {
	if or.cache != nil {
		if b, err := or.cache.Get(ctx, orderKey(id)); err == nil && len(b) > 0 {
			var order domain.Order
			if err := json.Unmarshal(b, &order); err == nil {
				return &order, nil
			}
		}
	}

	order, err := or.next.GetByIDWithItems(ctx, id)
	if err != nil {
		return nil, err
	}

	if or.cache != nil && order != nil {
		if b, err := json.Marshal(order); err == nil {
			_ = or.cache.Set(ctx, orderKey(id), b, or.ttl)
		}
	}

	return order, nil
}

func (or *OrderRepository) ListByUserID(ctx context.Context, userID uint64, offset, limit int) ([]domain.Order, error) {
	return or.next.ListByUserID(ctx, userID, offset, limit)
}

func (or *OrderRepository) ListAll(ctx context.Context, filter storage.OrderFilter) ([]domain.Order, error) {
	return or.next.ListAll(ctx, filter)
}

func (or *OrderRepository) ApplyCookDone(ctx context.Context, orderID, orderItemID uint64, cookedAt time.Time) (bool, error) {
	ready, err := or.next.ApplyCookDone(ctx, orderID, orderItemID, cookedAt)
	if err != nil {
		return false, err
	}
	if or.cache != nil {
		_ = or.cache.Delete(ctx, orderKey(orderID))
	}
	return ready, nil
}
