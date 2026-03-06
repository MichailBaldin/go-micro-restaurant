package storage

import (
	"context"

	"order-service/internal/domain"
)

type MenuAggregate struct {
	Menu       domain.Menu
	Categories []domain.ItemCategory
	Items      []MenuAggregateItem
}

type MenuAggregateItem struct {
	MenuItem domain.MenuItem
	Item     domain.Item
	Category domain.ItemCategory
}

type MenuReadRepository interface {
	GetActiveMenuAggregate(ctx context.Context, kind domain.MenuKind, subkind string) (*MenuAggregate, error)
}

type MenuRepository interface {
	Create(ctx context.Context, menu *domain.Menu) error
	GetByID(ctx context.Context, id uint64) (*domain.Menu, error)
	Update(ctx context.Context, menu *domain.Menu) error

	Activate(ctx context.Context, id uint64) error

	List(ctx context.Context, offset, limit int) ([]domain.Menu, error)
}

type MenuItemRepository interface {
	Upsert(ctx context.Context, item *domain.MenuItem) error
	GetByMenuAndItem(ctx context.Context, menuID, itemID uint64) (*domain.MenuItem, error)
	UpdateByMenuAndItem(ctx context.Context, menuID, itemID uint64) error
	DeleteByMenuAndItem(ctx context.Context, menuID, itemID uint64) error
	ListByMenuID(ctx context.Context, menuID uint64, offset, limit int) ([]domain.MenuItem, error)
}
