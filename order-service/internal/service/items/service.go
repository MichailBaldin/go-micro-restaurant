package items

import (
	"context"
	"time"

	"order-service/internal/domain"
	"order-service/internal/service"
	"order-service/internal/storage"
)

type Service struct {
	items      storage.ItemRepository
	categories storage.ItemCategoryRepository
}

func New(items storage.ItemRepository, categories storage.ItemCategoryRepository) *Service {
	return &Service{items: items, categories: categories}
}

func (s *Service) ListItems(ctx context.Context, offset, limit int) ([]ItemDTO, error) {
	list, err := s.items.List(ctx, offset, limit)
	if err != nil {
		return nil, err
	}
	res := make([]ItemDTO, 0, len(list))
	for _, item := range list {
		res = append(res, toDTO(item))
	}
	return res, nil
}

func (s *Service) CreateItem(ctx context.Context, cmd CreateItemCmd) (uint64, error) {
	if cmd.CategoryID == 0 || cmd.Name == "" || cmd.PrepTimeSec < 0 {
		return 0, service.ErrInvalid
	}
	if _, err := s.categories.GetByID(ctx, cmd.CategoryID); err != nil {
		return 0, service.NormalizeNotFound(err)
	}
	item := &domain.Item{
		CategoryID:      cmd.CategoryID,
		Name:            cmd.Name,
		Description:     cmd.Description,
		Price:           cmd.Price,
		IsActive:        cmd.IsActive,
		PreparationTime: time.Duration(cmd.PrepTimeSec) * time.Second,
	}
	if err := s.items.Create(ctx, item); err != nil {
		return 0, err
	}
	return item.ID, nil
}

func (s *Service) UpdateItem(ctx context.Context, id uint64, patch UpdateItemPatch) error {
	item, err := s.items.GetByID(ctx, id)
	if err != nil {
		return service.NormalizeNotFound(err)
	}
	if item == nil {
		return service.ErrNotFound
	}

	if patch.CategoryID != nil {
		if *patch.CategoryID == 0 {
			return service.ErrInvalid
		}
		if _, err := s.categories.GetByID(ctx, *patch.CategoryID); err != nil {
			return service.NormalizeNotFound(err)
		}
		item.CategoryID = *patch.CategoryID
	}
	if patch.Name != nil {
		item.Name = *patch.Name
	}
	if patch.Description != nil {
		item.Description = *patch.Description
	}
	if patch.Price != nil {
		item.Price = *patch.Price
	}
	if patch.IsActive != nil {
		item.IsActive = *patch.IsActive
	}
	if patch.PrepTimeSec != nil {
		if *patch.PrepTimeSec < 0 {
			return service.ErrInvalid
		}
		item.PreparationTime = time.Duration(*patch.PrepTimeSec) * time.Second
	}

	return s.items.Update(ctx, item)
}

func toDTO(item domain.Item) ItemDTO {
	return ItemDTO{
		ID:          item.ID,
		CategoryID:  item.CategoryID,
		Name:        item.Name,
		Description: item.Description,
		Price:       item.Price,
		IsActive:    item.IsActive,
		PrepTimeSec: int64(item.PreparationTime / time.Second),
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
