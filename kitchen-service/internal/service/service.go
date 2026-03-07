package service

import (
	"context"
	"fmt"
	"time"

	"kitchen-service/internal/domain"
	"kitchen-service/internal/monitoring"
	"kitchen-service/internal/storage"
)

type DonePublisher interface {
	PublishCookDone(ctx context.Context, evt domain.CookTaskDone) error
}

type Service struct {
	repo      storage.CookTaskRepository
	publisher DonePublisher
	metrics   *monitoring.Metrics
}

func New(repo storage.CookTaskRepository, publisher DonePublisher, metrics *monitoring.Metrics) *Service {
	return &Service{repo: repo, publisher: publisher, metrics: metrics}
}

func (s *Service) Process(ctx context.Context, req domain.CookTaskRequested, workerID string) (err error) {
	if s.metrics != nil {
		s.metrics.IncCookTasksReceived()
	}

	if req.OrderID == 0 || req.OrderItemID == 0 || req.ItemID == 0 || req.Quantity == 0 || req.PrepTimeSeconds < 0 {
		return fmt.Errorf("invalid cook task")
	}

	now := time.Now().UTC()
	shouldProcess, err := s.repo.Acquire(ctx, req, workerID, now)
	if err != nil {
		return err
	}
	if !shouldProcess {
		return nil
	}

	startedAt := time.Now()
	if s.metrics != nil {
		s.metrics.IncCookTasksProcessing()
		defer s.metrics.DecCookTasksProcessing()
		defer func() {
			s.metrics.ObserveCookTask(startedAt, err == nil)
		}()
	}

	timer := time.NewTimer(time.Duration(req.PrepTimeSeconds) * time.Second)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		_ = s.repo.MarkFailed(context.Background(), req.OrderItemID, ctx.Err().Error(), time.Now().UTC())
		return ctx.Err()
	case <-timer.C:
	}

	doneAt := time.Now().UTC()
	evt := domain.CookTaskDone{
		OrderID:     req.OrderID,
		OrderItemID: req.OrderItemID,
		CookedAt:    doneAt,
	}
	if err = s.publisher.PublishCookDone(ctx, evt); err != nil {
		_ = s.repo.MarkFailed(context.Background(), req.OrderItemID, err.Error(), time.Now().UTC())
		return err
	}

	if err = s.repo.MarkDone(ctx, req.OrderItemID, doneAt); err != nil {
		return err
	}
	return nil
}
