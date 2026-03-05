package domain

import "time"

const (
	OutboxEventCookTaskRequested = "cook.task.requested"
	OutboxEventCookTaskDone      = "cook.task.done"
)

type CookTaskRequested struct {
	OrderID         uint64 `json:"order_id"`
	OrderItemID     uint64 `json:"order_item_id"`
	ItemID          uint64 `json:"item_id"`
	CategoryID      uint64 `json:"category_id"`
	PrepTimeSeconds int64  `json:"prep_time_seconds"`
	Quantity        uint64 `json:"quantity"`
}

type CookTaskDone struct {
	OrderID     uint64    `json:"order_id"`
	OrderItemID uint64    `json:"order_item_id"`
	CookedAt    time.Time `json:"cooked_at"`
}
