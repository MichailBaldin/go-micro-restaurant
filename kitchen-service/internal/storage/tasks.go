package storage

import (
	"context"
	"time"

	"kitchen-service/internal/domain"
)

type CookTaskRepository interface {
	Acquire(ctx context.Context, req domain.CookTaskRequested, workerID string, now time.Time) (bool, error)
	MarkDone(ctx context.Context, orderItemID uint64, finishedAt time.Time) error
	MarkFailed(ctx context.Context, orderItemID uint64, errMsg string, finishedAt time.Time) error
}
