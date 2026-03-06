package storage

import (
	"context"
	"time"

	"order-service/internal/domain"
)

type OrderFilter struct {
	UserID uint64
	Status *domain.OrderStatus
	Offset int
	Limit  int
}

type OrderRepository interface {
	CreateWithItems(ctx context.Context, order *domain.Order) (*domain.Order, error)
	GetByIDWithItems(ctx context.Context, id uint64) (*domain.Order, error)
	ListByUserID(ctx context.Context, userID uint64, offset, limit int) ([]domain.Order, error)
	ListAll(ctx context.Context, filter OrderFilter) ([]domain.Order, error)
	ApplyCookDone(ctx context.Context, orderID, orderItemID uint64, cookedAt time.Time) (bool, error)
}
