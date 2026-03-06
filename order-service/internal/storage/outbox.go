package storage

import (
	"context"
	"time"
)

type OutboxStatus string

const (
	OutboxStatusPending OutboxStatus = "pending"
	OutboxStatusSent    OutboxStatus = "sent"
	OutboxStatusFailed  OutboxStatus = "failed"
)

type OutboxEvent struct {
	ID          uint64
	EventType   string
	EventKey    string
	Payload     []byte
	Status      OutboxStatus
	Attempts    int
	LastError   string
	CreatedAt   time.Time
	AvailableAt time.Time
	SentAt      *time.Time
}

type OutboxRepository interface {
	ListPending(ctx context.Context, limit int) ([]OutboxEvent, error)
	MarkSent(ctx context.Context, id uint64, sentAt time.Time) error
	MarkFailed(ctx context.Context, id uint64, errMsg string, nextAvailableAt time.Time) error
}
