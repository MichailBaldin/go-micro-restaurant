package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"order-service/internal/domain"
	"order-service/internal/service/orders"

	"github.com/segmentio/kafka-go"
)

type CookDoneConsumer struct {
	log *slog.Logger
	cfg Config
	svc *orders.Service
	r   *kafka.Reader
}

func NewCookDoneConsumer(log *slog.Logger, cfg Config, svc *orders.Service) (*CookDoneConsumer, error) {
	if log == nil {
		log = slog.Default()
	}
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("kafka brokers are empty")
	}
	if cfg.CookDoneTopic == "" {
		return nil, errors.New("cook done topic is empty")
	}
	if cfg.GroupID == "" {
		return nil, errors.New("kafka group id is empty")
	}
	if svc == nil {
		return nil, errors.New("orders service is nil")
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		Topic:          cfg.CookDoneTopic,
		GroupID:        cfg.GroupID,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: 0,
	})
	return &CookDoneConsumer{log: log, cfg: cfg, svc: svc, r: reader}, nil
}

func (c *CookDoneConsumer) Close() error {
	if c.r != nil {
		return c.r.Close()
	}
	return nil
}

func (c *CookDoneConsumer) Run(ctx context.Context) error {
	for {
		msg, err := c.r.FetchMessage(ctx)
		if err != nil {
			return err
		}

		if err := c.handleMessage(ctx, msg); err != nil {
			c.log.Error("cook.done handler failed", "error", err, "partition", msg.Partition, "offset", msg.Offset)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(500 * time.Millisecond):
			}
			continue
		}

		if err := c.r.CommitMessages(ctx, msg); err != nil {
			return err
		}
	}
}

func (c *CookDoneConsumer) handleMessage(ctx context.Context, msg kafka.Message) error {
	var evt domain.CookTaskDone
	if err := json.Unmarshal(msg.Value, &evt); err != nil {
		return err
	}

	if evt.CookedAt.IsZero() {
		evt.CookedAt = time.Now().UTC()
	}

	_, err := c.svc.HandleCookDone(ctx, evt)
	return err
}
