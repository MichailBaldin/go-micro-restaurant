package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type OrderStatus string

const (
	OrderStatusInProgress OrderStatus = "in_progress"
	OrderStatusReady      OrderStatus = "ready"
)

type OrderItemStatus string

const (
	OrderItemStatusPending OrderItemStatus = "pending"
	OrderItemStatusCooking OrderItemStatus = "cooking"
	OrderItemStatusReady   OrderItemStatus = "ready"
	OrderItemStatusFailed  OrderItemStatus = "failed"
)

type (
	Order struct {
		ID     uint64
		UserID uint64
		MenuID uint64
		Status OrderStatus

		Total  decimal.Decimal
		Paid   decimal.Decimal
		Change decimal.Decimal

		CreatedAt time.Time
		UpdatedAt time.Time

		Items []OrderItem
	}

	OrderItem struct {
		ID      uint64
		OrderID uint64
		ItemID  uint64

		// snapshots for history
		ItemName        string
		ItemCategoryID  uint64
		ItemPrice       decimal.Decimal
		PrepTimeSeconds int64

		Quantity   uint64
		OrderPrice decimal.Decimal
		Status     OrderItemStatus
		CreatedAt  time.Time
		UpdatedAt  time.Time
	}
)
