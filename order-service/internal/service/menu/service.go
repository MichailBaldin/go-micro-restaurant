package menu

import (
	"context"
	"time"

	"order-service/internal/domain"
	"order-service/internal/service"
	"order-service/internal/storage"

	"github.com/shopspring/decimal"
)

type Service struct {
	menuRead storage.MenuReadRepository
	menu     storage.MenuRepository
	menuItem storage.MenuItemRepository
}

func New(menuRead storage.MenuReadRepository, menu storage.MenuRepository, menuItem storage.MenuItemRepository) *Service {
	return &Service{
		menuRead: menuRead,
		menu:     menu,
		menuItem: menuItem,
	}
}

func (s *Service) GetActiveMenu(ctx context.Context, kind domain.MenuKind, subkind string) (MenuDTO, error) {
	agg, err := s.menuRead.GetActiveMenuAggregate(ctx, kind, subkind)
	if err != nil {
		return MenuDTO{}, err
	}
	if agg == nil {
		return MenuDTO{}, service.ErrNotFound
	}

	res := MenuDTO{
		Menu: MenuRowDTO{
			ID:        agg.Menu.ID,
			Kind:      agg.Menu.Kind,
			Subkind:   agg.Menu.Subkind,
			Name:      agg.Menu.Name,
			IsActive:  agg.Menu.IsActive,
			CreatedAt: agg.Menu.CreatedAt,
			UpdatedAt: agg.Menu.UpdatedAt,
		},
	}

	res.Categories = make([]CategoryDTO, 0, len(agg.Categories))
	for _, category := range agg.Categories {
		res.Categories = append(res.Categories, CategoryDTO{ID: category.ID, Name: category.Name})
	}

	res.Items = make([]MenuAggregateItemDTO, 0, len(agg.Items))
	for _, item := range agg.Items {
		res.Items = append(res.Items, MenuAggregateItemDTO{
			MenuItem: MenuItemDTO{
				ID:          item.MenuItem.ID,
				MenuID:      item.MenuItem.MenuID,
				ItemID:      item.MenuItem.ItemID,
				Price:       item.MenuItem.Price,
				IsAvailable: item.MenuItem.IsAvailable,
			},
			Item: ItemDTO{
				ID:          item.Item.ID,
				CategoryID:  item.Item.CategoryID,
				Name:        item.Item.Name,
				Description: item.Item.Description,
				Price:       item.Item.Price,
				IsActive:    item.Item.IsActive,
				PrepTimeSec: int64(item.Item.PreparationTime / time.Second),
			},
			Category: CategoryDTO{ID: item.Category.ID, Name: item.Category.Name},
		})
	}
	return res, nil
}

func (s *Service) GetMenuByID(ctx context.Context, id uint64) (MenuRowDTO, error) {
	menu, err := s.menu.GetByID(ctx, id)
	if err != nil {
		return MenuRowDTO{}, service.NormalizeNotFound(err)
	}
	if menu == nil {
		return MenuRowDTO{}, service.ErrNotFound
	}
	return MenuRowDTO{
		ID:        menu.ID,
		Kind:      menu.Kind,
		Subkind:   menu.Subkind,
		Name:      menu.Name,
		IsActive:  menu.IsActive,
		CreatedAt: menu.CreatedAt,
		UpdatedAt: menu.UpdatedAt,
	}, nil
}

func (s *Service) ListMenus(ctx context.Context, offset, limit int) ([]MenuRowDTO, error) {
	menus, err := s.menu.List(ctx, offset, limit)
	if err != nil {
		return nil, err
	}
	res := make([]MenuRowDTO, 0, len(menus))
	for _, menu := range menus {
		res = append(res, MenuRowDTO{
			ID:        menu.ID,
			Kind:      menu.Kind,
			Subkind:   menu.Subkind,
			Name:      menu.Name,
			IsActive:  menu.IsActive,
			CreatedAt: menu.CreatedAt,
			UpdatedAt: menu.UpdatedAt,
		})
	}
	return res, nil
}

func (s *Service) CreateMenu(ctx context.Context, cmd CreateMenuCmd) (uint64, error) {
	if cmd.Kind == "" || cmd.Name == "" {
		return 0, service.ErrInvalid
	}

	menu := &domain.Menu{
		Kind:     cmd.Kind,
		Subkind:  cmd.Subkind,
		Name:     cmd.Name,
		IsActive: false,
	}
	if err := s.menu.Create(ctx, menu); err != nil {
		return 0, err
	}
	return menu.ID, nil
}

func (s *Service) UpdateMenu(ctx context.Context, id uint64, patch UpdateMenuPatch) error {
	m, err := s.menu.GetByID(ctx, id)
	if err != nil {
		return service.NormalizeNotFound(err)
	}
	if m == nil {
		return service.ErrNotFound
	}

	if patch.Kind != nil {
		m.Kind = *patch.Kind
	}
	if patch.Subkind != nil {
		m.Subkind = *patch.Subkind
	}
	if patch.Name != nil {
		m.Name = *patch.Name
	}

	return s.menu.Update(ctx, m)
}

func (s *Service) ActivateMenu(ctx context.Context, id uint64) error {
	if _, err := s.menu.GetByID(ctx, id); err != nil {
		return service.NormalizeNotFound(err)
	}
	return s.menu.Activate(ctx, id)
}

func (s *Service) UpsertMenuItem(ctx context.Context, menuID, itemID uint64, price decimal.Decimal, isAvailable bool) error {
	menuItem := &domain.MenuItem{
		MenuID:      menuID,
		ItemID:      itemID,
		Price:       price,
		IsAvailable: isAvailable,
	}
	return s.menuItem.Upsert(ctx, menuItem)
}

func (s *Service) UpdateMenuItem(ctx context.Context, menuID, itemID uint64) error {
	return s.menuItem.UpdateByMenuAndItem(ctx, menuID, itemID)
}
