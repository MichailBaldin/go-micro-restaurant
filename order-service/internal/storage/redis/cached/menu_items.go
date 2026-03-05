package cached

import (
	"context"

	"order-service/internal/domain"
	"order-service/internal/storage"
)

type MenuItemRepository struct {
	next  storage.MenuItemRepository
	cache storage.CacheRepository
}

func NewMenuItemRepository(next storage.MenuItemRepository, cache storage.CacheRepository) *MenuItemRepository {
	return &MenuItemRepository{
		next:  next,
		cache: cache,
	}
}

func (mr *MenuItemRepository) Upsert(ctx context.Context, item *domain.MenuItem) error {
	if err := mr.next.Upsert(ctx, item); err != nil {
		return err
	}
	mr.invalidateActiveMenus(ctx)
	return nil
}

func (mr *MenuItemRepository) GetByMenuAndItem(ctx context.Context, menuID, itemID uint64) (*domain.MenuItem, error) {
	return mr.next.GetByMenuAndItem(ctx, menuID, itemID)
}

func (mr *MenuItemRepository) ListByMenuID(ctx context.Context, menuID uint64, offset, limit int) ([]domain.MenuItem, error) {
	return mr.next.ListByMenuID(ctx, menuID, offset, limit)
}

func (mr *MenuItemRepository) DeleteByMenuAndItem(ctx context.Context, menuID, itemID uint64) error {
	if err := mr.next.DeleteByMenuAndItem(ctx, menuID, itemID); err != nil {
		return err
	}
	mr.invalidateActiveMenus(ctx)
	return nil
}

func (mr *MenuItemRepository) UpdateByMenuAndItem(ctx context.Context, menuID, itemID uint64) error {
	if err := mr.next.UpdateByMenuAndItem(ctx, menuID, itemID); err != nil {
		return err
	}
	mr.invalidateActiveMenus(ctx)
	return nil
}

func (mr *MenuItemRepository) invalidateActiveMenus(ctx context.Context) {
	if mr.cache == nil {
		return
	}
	_ = mr.cache.DeleteByPrefix(ctx, menuActiveKeyPrefixPattern())
}
