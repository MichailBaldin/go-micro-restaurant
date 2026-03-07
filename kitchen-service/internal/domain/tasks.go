package domain

import "time"

type CookTaskStatus string

const (
	CookTaskStatusProcessing CookTaskStatus = "processing"
	CookTaskStatusDone       CookTaskStatus = "done"
	CookTaskStatusFailed     CookTaskStatus = "failed"
)

type CookTask struct {
	ID              uint64
	OrderID         uint64
	OrderItemID     uint64
	ItemID          uint64
	CategoryID      uint64
	PrepTimeSeconds int64
	Quantity        uint64
	Status          CookTaskStatus
	WorkerID        string
	StartedAt       time.Time
	FinishedAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	LastError       string
}
