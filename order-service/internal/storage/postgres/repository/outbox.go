package repository

import (
	"context"
	"time"

	"order-service/internal/storage"
	"order-service/internal/storage/postgres"

	"github.com/Masterminds/squirrel"
)

type OutboxRepository struct {
	db *postgres.PostgresDB
}

func NewOutboxRepository(db *postgres.PostgresDB) *OutboxRepository {
	return &OutboxRepository{
		db: db,
	}
}

func (or *OutboxRepository) ListPending(ctx context.Context, limit int) ([]storage.OutboxEvent, error) {
	if limit <= 0 {
		limit = 100
	}

	q := or.db.QueryBuilder.
		Select(
			"id",
			"event_type",
			"event_key",
			"payload",
			"status",
			"attempts",
			"last_error",
			"created_at",
			"available_at",
			"sent_at",
		).
		From("outbox_events").
		Where(squirrel.Eq{"status": string(storage.OutboxStatusPending)}).
		Where(squirrel.LtOrEq{"available_at": time.Now().UTC()}).
		OrderBy("id ASC").
		Limit(uint64(limit))

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := or.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]storage.OutboxEvent, 0, limit)
	for rows.Next() {
		var event storage.OutboxEvent
		var (
			id        int64
			statusStr string
		)
		if err := rows.Scan(
			&id,
			&event.EventType,
			&event.EventKey,
			&event.Payload,
			&statusStr,
			&event.Attempts,
			&event.LastError,
			&event.CreatedAt,
			&event.AvailableAt,
			&event.SentAt,
		); err != nil {
			return nil, err
		}

		event.ID = uint64(id)
		event.Status = storage.OutboxStatus(statusStr)
		res = append(res, event)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (or *OutboxRepository) MarkSent(ctx context.Context, id uint64, sentAt time.Time) error {
	q := or.db.QueryBuilder.
		Update("outbox_events").
		Set("status", string(storage.OutboxStatusSent)).
		Set("sent_at", sentAt.UTC()).
		Where(squirrel.Eq{"id": int64(id)})

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}
	_, err = or.db.Exec(ctx, sql, args...)
	return err
}

func (or *OutboxRepository) MarkFailed(ctx context.Context, id uint64, errMsg string, nextAvailableAt time.Time) error {
	q := or.db.QueryBuilder.
		Update("outbox_events").
		Set("attempts", squirrel.Expr("attempts + 1")).
		Set("last_error", errMsg).
		Set("available_at", nextAvailableAt.UTC()).
		Where(squirrel.Eq{"id": int64(id)})

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}
	_, err = or.db.Exec(ctx, sql, args...)
	return err
}
