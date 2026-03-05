package orders

import (
	"time"

	"order-service/internal/domain"

	"github.com/shopspring/decimal"
)

type OrderDTO struct {
	ID     uint64             `json:"id"`
	UserID uint64             `json:"user_id"`
	MenuID uint64             `json:"menu_id"`
	Status domain.OrderStatus `json:"status"`

	Total  decimal.Decimal `json:"total"`
	Paid   decimal.Decimal `json:"paid"`
	Change decimal.Decimal `json:"change"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Items []OrderItemDTO `json:"items"`
}

type OrderItemDTO struct {
	ID              uint64                 `json:"id"`
	OrderID         uint64                 `json:"order_id"`
	ItemID          uint64                 `json:"item_id"`
	ItemName        string                 `json:"item_name"`
	CategoryID      uint64                 `json:"category_id"`
	ItemPrice       decimal.Decimal        `json:"item_price"`
	PrepTimeSeconds int64                  `json:"prep_time_seconds"`
	Quantity        uint64                 `json:"quantity"`
	OrderPrice      decimal.Decimal        `json:"order_price"`
	Status          domain.OrderItemStatus `json:"status"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
}

type OrderSummaryDTO struct {
	ID        uint64             `json:"id"`
	UserID    uint64             `json:"user_id"`
	MenuID    uint64             `json:"menu_id"`
	Status    domain.OrderStatus `json:"status"`
	Total     decimal.Decimal    `json:"total"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}
