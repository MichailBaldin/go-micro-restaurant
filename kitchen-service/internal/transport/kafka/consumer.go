package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"kitchen-service/internal/domain"
	"kitchen-service/internal/service"

	"github.com/segmentio/kafka-go"
)

type CookTaskConsumer struct {
	log     *slog.Logger
	reader  *kafka.Reader
	svc     *service.Service
	workers int
}

type workerResult struct {
	msg kafka.Message
	err error
}

func NewCookTaskConsumer(log *slog.Logger, cfg Config, workers int, svc *service.Service) (*CookTaskConsumer, error) {
	if log == nil {
		log = slog.Default()
	}
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("kafka brokers are empty")
	}
	if cfg.CookTaskTopic == "" {
		return nil, errors.New("cook task topic is empty")
	}
	if cfg.GroupID == "" {
		return nil, errors.New("kafka group id is empty")
	}
	if workers <= 0 {
		workers = 1
	}
	if svc == nil {
		return nil, errors.New("cooking service is nil")
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		Topic:          cfg.CookTaskTopic,
		GroupID:        cfg.GroupID,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: 0,
	})

	return &CookTaskConsumer{log: log, reader: reader, svc: svc, workers: workers}, nil
}

func (c *CookTaskConsumer) Close() error {
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}

func (c *CookTaskConsumer) Run(ctx context.Context) error {
	jobs := make(chan kafka.Message, c.workers*2)
	results := make(chan workerResult, c.workers*2)
	fetchErrCh := make(chan error, 1)

	var wg sync.WaitGroup
	for i := 0; i < c.workers; i++ {
		wg.Add(1)
		go func(workerIdx int) {
			defer wg.Done()
			workerID := fmt.Sprintf("worker-%d", workerIdx+1)
			for msg := range jobs {
				results <- workerResult{msg: msg, err: c.handleMessage(ctx, msg, workerID)}
			}
		}(i)
	}

	go func() {
		defer close(jobs)
		for {
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
					fetchErrCh <- err
				}
				close(fetchErrCh)
				return
			}
			select {
			case jobs <- msg:
			case <-ctx.Done():
				close(fetchErrCh)
				return
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err, ok := <-fetchErrCh:
			if ok && err != nil {
				return err
			}
			fetchErrCh = nil
		case res, ok := <-results:
			if !ok {
				return nil
			}
			if res.err != nil {
				c.log.Error("cook task handler failed", "error", res.err, "partition", res.msg.Partition, "offset", res.msg.Offset)
				continue
			}
			if err := c.reader.CommitMessages(ctx, res.msg); err != nil {
				return err
			}
		}
	}
}

func (c *CookTaskConsumer) handleMessage(ctx context.Context, msg kafka.Message, workerID string) error {
	var req domain.CookTaskRequested
	if err := json.Unmarshal(msg.Value, &req); err != nil {
		return err
	}
	return c.svc.Process(ctx, req, workerID)
}
