package cached

import (
	"context"

	"order-service/internal/domain"
	"order-service/internal/storage"
)

type MenuRepository struct {
	next  storage.MenuRepository
	cache storage.CacheRepository
}

func NewMenuRepository(next storage.MenuRepository, cache storage.CacheRepository) *MenuRepository {
	return &MenuRepository{
		next:  next,
		cache: cache,
	}
}

func (mr *MenuRepository) Create(ctx context.Context, menu *domain.Menu) error {
	if err := mr.next.Create(ctx, menu); err != nil {
		return err
	}
	mr.invalidateActiveMenus(ctx)
	return nil
}

func (mr *MenuRepository) GetByID(ctx context.Context, id uint64) (*domain.Menu, error) {
	return mr.next.GetByID(ctx, id)
}

func (mr *MenuRepository) Update(ctx context.Context, menu *domain.Menu) error {
	if err := mr.next.Update(ctx, menu); err != nil {
		return err
	}
	mr.invalidateActiveMenus(ctx)
	return nil
}

func (mr *MenuRepository) Activate(ctx context.Context, id uint64) error {
	if err := mr.next.Activate(ctx, id); err != nil {
		return err
	}
	mr.invalidateActiveMenus(ctx)
	return nil
}

func (mr *MenuRepository) List(ctx context.Context, offset, limit int) ([]domain.Menu, error) {
	return mr.next.List(ctx, offset, limit)
}

func (mr *MenuRepository) invalidateActiveMenus(ctx context.Context) {
	if mr.cache == nil {
		return
	}
	_ = mr.cache.DeleteByPrefix(ctx, menuActiveKeyPrefixPattern())
}
