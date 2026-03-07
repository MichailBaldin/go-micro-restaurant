package repository

import (
	"context"
	"errors"
	"time"

	"kitchen-service/internal/domain"
	"kitchen-service/internal/storage/postgres"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type CookTaskRepository struct {
	db *postgres.PostgresDB
}

func NewCookTaskRepository(db *postgres.PostgresDB) *CookTaskRepository {
	return &CookTaskRepository{db: db}
}

func (r *CookTaskRepository) Acquire(ctx context.Context, req domain.CookTaskRequested, workerID string, now time.Time) (bool, error) {
	shouldProcess := false

	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		selectSQL, selectArgs, err := r.db.QueryBuilder.
			Select("status").
			From("cook_tasks").
			Where(squirrel.Eq{"order_item_id": int64(req.OrderItemID)}).
			Suffix("FOR UPDATE").
			ToSql()
		if err != nil {
			return err
		}

		var status string
		err = tx.QueryRow(ctx, selectSQL, selectArgs...).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			insertSQL, insertArgs, err := r.db.QueryBuilder.
				Insert("cook_tasks").
				Columns(
					"order_id",
					"order_item_id",
					"item_id",
					"category_id",
					"prep_time_seconds",
					"quantity",
					"status",
					"worker_id",
					"started_at",
					"created_at",
					"updated_at",
				).
				Values(
					int64(req.OrderID),
					int64(req.OrderItemID),
					int64(req.ItemID),
					int64(req.CategoryID),
					req.PrepTimeSeconds,
					int64(req.Quantity),
					string(domain.CookTaskStatusProcessing),
					workerID,
					now.UTC(),
					now.UTC(),
					now.UTC(),
				).
				ToSql()
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, insertSQL, insertArgs...); err != nil {
				return err
			}
			shouldProcess = true
			return nil
		}
		if err != nil {
			return err
		}

		if status == string(domain.CookTaskStatusDone) {
			shouldProcess = false
			return nil
		}

		updateSQL, updateArgs, err := r.db.QueryBuilder.
			Update("cook_tasks").
			Set("status", string(domain.CookTaskStatusProcessing)).
			Set("worker_id", workerID).
			Set("started_at", now.UTC()).
			Set("finished_at", nil).
			Set("last_error", "").
			Set("updated_at", now.UTC()).
			Where(squirrel.Eq{"order_item_id": int64(req.OrderItemID)}).
			ToSql()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, updateSQL, updateArgs...); err != nil {
			return err
		}

		shouldProcess = true
		return nil
	})
	if err != nil {
		return false, err
	}

	return shouldProcess, nil
}

func (r *CookTaskRepository) MarkDone(ctx context.Context, orderItemID uint64, finishedAt time.Time) error {
	sql, args, err := r.db.QueryBuilder.
		Update("cook_tasks").
		Set("status", string(domain.CookTaskStatusDone)).
		Set("finished_at", finishedAt.UTC()).
		Set("updated_at", finishedAt.UTC()).
		Where(squirrel.Eq{"order_item_id": int64(orderItemID)}).
		ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, sql, args...)
	return err
}

func (r *CookTaskRepository) MarkFailed(ctx context.Context, orderItemID uint64, errMsg string, finishedAt time.Time) error {
	sql, args, err := r.db.QueryBuilder.
		Update("cook_tasks").
		Set("status", string(domain.CookTaskStatusFailed)).
		Set("finished_at", finishedAt.UTC()).
		Set("last_error", errMsg).
		Set("updated_at", finishedAt.UTC()).
		Where(squirrel.Eq{"order_item_id": int64(orderItemID)}).
		ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, sql, args...)
	return err
}
