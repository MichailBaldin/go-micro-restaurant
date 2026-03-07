package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"kitchen-service/internal/domain"

	"github.com/segmentio/kafka-go"
)

type DoneProducer struct {
	w     *kafka.Writer
	topic string
}

func NewDoneProducer(cfg Config) (*DoneProducer, error) {
	if len(cfg.Brokers) == 0 {
		return nil, errors.New("kafka brokers are empty")
	}
	if cfg.CookDoneTopic == "" {
		return nil, errors.New("cook done topic is empty")
	}

	return &DoneProducer{
		topic: cfg.CookDoneTopic,
		w: &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			BatchTimeout: 50 * time.Millisecond,
			RequiredAcks: kafka.RequireOne,
		},
	}, nil
}

func (p *DoneProducer) Close() error {
	if p.w != nil {
		return p.w.Close()
	}
	return nil
}

func (p *DoneProducer) PublishCookDone(ctx context.Context, evt domain.CookTaskDone) error {
	payload, err := json.Marshal(evt)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Topic: p.topic,
		Key:   []byte("order-item:" + itoa(evt.OrderItemID)),
		Value: payload,
		Headers: []kafka.Header{
			{Key: "event_type", Value: []byte("cook.task.done")},
		},
	}
	return p.w.WriteMessages(ctx, msg)
}

func itoa(v uint64) string {
	return strconv.FormatUint(v, 10)
}
