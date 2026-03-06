package kafka

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"order-service/internal/domain"
	"order-service/internal/storage"

	"github.com/segmentio/kafka-go"
)

type OutboxPublisher struct {
	log   *slog.Logger
	cfg   Config
	outbx storage.OutboxRepository
	w     *kafka.Writer

	pollInterval time.Duration
	batchSize    int
}

type OutboxPublisherOption func(*OutboxPublisher)

func WithPollInterval(d time.Duration) OutboxPublisherOption {
	return func(op *OutboxPublisher) {
		if d > 0 {
			op.pollInterval = d
		}
	}
}

func WithBatchSize(n int) OutboxPublisherOption {
	return func(op *OutboxPublisher) {
		if n > 0 {
			op.batchSize = n
		}
	}
}

func NewOutboxPublisher(log *slog.Logger, cfg Config, outbx storage.OutboxRepository, opts ...OutboxPublisherOption) (*OutboxPublisher, error) {
	if log == nil {
		log = slog.Default()
	}
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("kafka brokers are empty")
	}
	if outbx == nil {
		return nil, errors.New("outbox repository is nil")
	}

	pub := &OutboxPublisher{
		log:          log,
		cfg:          cfg,
		outbx:        outbx,
		pollInterval: 500 * time.Millisecond,
		batchSize:    100,
		w: &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			BatchTimeout: 50 * time.Millisecond,
			RequiredAcks: kafka.RequireOne,
		},
	}
	for _, opt := range opts {
		opt(pub)
	}
	return pub, nil
}

func (p *OutboxPublisher) Close() error {
	if p.w != nil {
		return p.w.Close()
	}
	return nil
}

func (p *OutboxPublisher) Run(ctx context.Context) error {
	t := time.NewTicker(p.pollInterval)
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
			if err := p.publishOne(ctx); err != nil {
				p.log.Error("outbox publish tick failed", "error", err)
			}
		}
	}
}

func (p *OutboxPublisher) publishOne(ctx context.Context) error {
	events, err := p.outbx.ListPending(ctx, p.batchSize)
	if err != nil {
		return err
	}
	if len(events) == 0 {
		return nil
	}

	for _, e := range events {
		topic, ok := p.routeTopic(e.EventType)
		if !ok {
			_ = p.outbx.MarkFailed(ctx, e.ID, "unknown event type: "+e.EventType, time.Now().UTC().Add(10*time.Minute))
			continue
		}

		msg := kafka.Message{
			Topic: topic,
			Key:   []byte(e.EventKey),
			Value: e.Payload,
			Headers: []kafka.Header{
				{Key: "event_type", Value: []byte(e.EventType)},
			},
		}

		if err := p.w.WriteMessages(ctx, msg); err != nil {
			next := nextRetryTime(e.Attempts)
			_ = p.outbx.MarkFailed(ctx, e.ID, err.Error(), next)
			continue
		}

		if err := p.outbx.MarkSent(ctx, e.ID, time.Now().UTC()); err != nil {
			p.log.Error("failed to mark outbox event as sent", "event_id", e.ID, "error", err)
		}
	}
	return nil
}

func (p *OutboxPublisher) routeTopic(eventType string) (string, bool) {
	switch eventType {
	case domain.OutboxEventCookTaskRequested:
		return p.cfg.CookTaskTopic, true
	default:
		return "", false
	}
}

func nextRetryTime(currentAttempts int) time.Time {
	a := currentAttempts + 1
	d := time.Duration(1<<min(a, 6)) * time.Second
	if d > 2*time.Minute {
		d = 2 * time.Minute
	}
	return time.Now().UTC().Add(d)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
