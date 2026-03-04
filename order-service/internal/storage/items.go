package storage

import (
	"context"

	"order-service/internal/domain"
)

type ItemRepository interface {
	Create(ctx context.Context, item *domain.Item) error
	GetByID(ctx context.Context, id uint64) (*domain.Item, error)
	Update(ctx context.Context, item *domain.Item) error
	List(ctx context.Context, offset, limit int) ([]domain.Item, error)
}

type ItemCategoryRepository interface {
	Create(ctx context.Context, category *domain.ItemCategory) error
	GetByID(ctx context.Context, id uint64) (*domain.ItemCategory, error)
	Update(ctx context.Context, category *domain.ItemCategory) error
	ListAll(ctx context.Context) ([]domain.ItemCategory, error)
}
