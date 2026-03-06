package orders

import (
	"context"
	"time"

	"order-service/internal/domain"
	"order-service/internal/service"
	"order-service/internal/storage"

	"github.com/shopspring/decimal"
)

type Service struct {
	orders   storage.OrderRepository
	menus    storage.MenuRepository
	menuItem storage.MenuItemRepository
	items    storage.ItemRepository
}

func New(
	orders storage.OrderRepository,
	menus storage.MenuRepository,
	menuItem storage.MenuItemRepository,
	items storage.ItemRepository,
) *Service {
	return &Service{
		orders:   orders,
		menus:    menus,
		menuItem: menuItem,
		items:    items,
	}
}

func (s *Service) CreateOrder(ctx context.Context, userID uint64, cmd CreateOrderCmd) (uint64, error) {
	if userID == 0 || cmd.MenuID == 0 || len(cmd.Items) == 0 {
		return 0, service.ErrInvalid
	}

	menu, err := s.menus.GetByID(ctx, cmd.MenuID)
	if err != nil {
		return 0, service.NormalizeNotFound(err)
	}
	if menu == nil || !menu.IsActive {
		return 0, service.ErrNotFound
	}

	order := &domain.Order{
		UserID: userID,
		MenuID: cmd.MenuID,
		Status: domain.OrderStatusInProgress,
		Paid:   decimal.Zero,
		Change: decimal.Zero,
		Items:  make([]domain.OrderItem, 0, len(cmd.Items)),
	}

	var total decimal.Decimal

	for _, it := range cmd.Items {
		if it.ItemID == 0 || it.Quantity == 0 {
			return 0, service.ErrInvalid
		}

		mi, err := s.menuItem.GetByMenuAndItem(ctx, cmd.MenuID, it.ItemID)
		if err != nil {
			return 0, service.NormalizeNotFound(err)
		}
		if mi == nil || !mi.IsAvailable {
			return 0, service.ErrNotFound
		}

		item, err := s.items.GetByID(ctx, it.ItemID)
		if err != nil {
			return 0, service.NormalizeNotFound(err)
		}
		if item == nil || !item.IsActive {
			return 0, service.ErrNotFound
		}

		qty := decimal.NewFromInt(int64(it.Quantity))
		line := mi.Price.Mul(qty)
		total = total.Add(line)

		order.Items = append(order.Items, domain.OrderItem{
			ItemID:          it.ItemID,
			ItemName:        item.Name,
			ItemCategoryID:  item.CategoryID,
			ItemPrice:       mi.Price,
			PrepTimeSeconds: int64(item.PreparationTime / time.Second),
			Quantity:        it.Quantity,
			OrderPrice:      line,
			Status:          domain.OrderItemStatusPending,
		})
	}

	order.Total = total

	created, err := s.orders.CreateWithItems(ctx, order)
	if err != nil {
		return 0, err
	}
	if created == nil {
		return 0, service.ErrInvalid
	}

	return created.ID, nil
}

func (s *Service) GetOrder(ctx context.Context, userID, orderID uint64) (OrderDTO, error) {
	ord, err := s.orders.GetByIDWithItems(ctx, orderID)
	if err != nil {
		return OrderDTO{}, service.NormalizeNotFound(err)
	}
	if ord == nil {
		return OrderDTO{}, service.ErrNotFound
	}
	if userID != 0 && ord.UserID != userID {
		return OrderDTO{}, service.ErrForbidden
	}

	return toOrderDTO(ord), nil
}

func (s *Service) ListMyOrders(ctx context.Context, userID uint64, q ListOrdersQuery) ([]OrderSummaryDTO, error) {
	orders, err := s.orders.ListByUserID(ctx, userID, q.Offset, q.Limit)
	if err != nil {
		return nil, err
	}
	res := make([]OrderSummaryDTO, 0, len(orders))
	for _, o := range orders {
		res = append(res, OrderSummaryDTO{
			ID:        o.ID,
			UserID:    o.UserID,
			MenuID:    o.MenuID,
			Status:    o.Status,
			Total:     o.Total,
			CreatedAt: o.CreatedAt,
			UpdatedAt: o.UpdatedAt,
		})
	}
	return res, nil
}

func (s *Service) AdminListOrders(ctx context.Context, filter storage.OrderFilter) ([]OrderSummaryDTO, error) {
	orders, err := s.orders.ListAll(ctx, filter)
	if err != nil {
		return nil, err
	}
	res := make([]OrderSummaryDTO, 0, len(orders))
	for _, o := range orders {
		res = append(res, OrderSummaryDTO{
			ID:        o.ID,
			UserID:    o.UserID,
			MenuID:    o.MenuID,
			Status:    o.Status,
			Total:     o.Total,
			CreatedAt: o.CreatedAt,
			UpdatedAt: o.UpdatedAt,
		})
	}
	return res, nil
}

// HandleCookDone is a domain handler for kitchen completion events.
// It is transport-agnostic: Kafka consumer will decode event and call this.
func (s *Service) HandleCookDone(ctx context.Context, evt domain.CookTaskDone) (bool, error) {
	if evt.OrderID == 0 || evt.OrderItemID == 0 {
		return false, service.ErrInvalid
	}
	return s.orders.ApplyCookDone(ctx, evt.OrderID, evt.OrderItemID, evt.CookedAt)
}

func toOrderDTO(o *domain.Order) OrderDTO {
	res := OrderDTO{
		ID:        o.ID,
		UserID:    o.UserID,
		MenuID:    o.MenuID,
		Status:    o.Status,
		Total:     o.Total,
		Paid:      o.Paid,
		Change:    o.Change,
		CreatedAt: o.CreatedAt,
		UpdatedAt: o.UpdatedAt,
		Items:     make([]OrderItemDTO, 0, len(o.Items)),
	}
	for _, it := range o.Items {
		res.Items = append(res.Items, OrderItemDTO{
			ID:              it.ID,
			OrderID:         it.OrderID,
			ItemID:          it.ItemID,
			ItemName:        it.ItemName,
			CategoryID:      it.ItemCategoryID,
			ItemPrice:       it.ItemPrice,
			PrepTimeSeconds: it.PrepTimeSeconds,
			Quantity:        it.Quantity,
			OrderPrice:      it.OrderPrice,
			Status:          it.Status,
			CreatedAt:       it.CreatedAt,
			UpdatedAt:       it.UpdatedAt,
		})
	}
	return res
}
