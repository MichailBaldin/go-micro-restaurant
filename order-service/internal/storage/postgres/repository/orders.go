package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"order-service/internal/domain"
	"order-service/internal/storage"
	"order-service/internal/storage/postgres"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type OrderRepository struct {
	db *postgres.PostgresDB
}

func NewOrderRepository(db *postgres.PostgresDB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (or *OrderRepository) CreateWithItems(ctx context.Context, order *domain.Order) (*domain.Order, error) {
	if order == nil {
		return nil, fmt.Errorf("order is nil")
	}

	if len(order.Items) == 0 {
		return nil, fmt.Errorf("order must contain at least one item")
	}

	now := time.Now().UTC()

	var orderID int64
	err := pgx.BeginFunc(ctx, or.db, func(tx pgx.Tx) error {
		orderInsert := or.db.QueryBuilder.
			Insert("orders").
			Columns(
				"user_id",
				"menu_id",
				"status",
				"total_amount",
				"paid_amount",
				"change_amount",
				"created_at",
				"updated_at",
			).
			Values(
				int64(order.UserID),
				int64(order.MenuID),
				string(order.Status),
				order.Total,
				order.Paid,
				order.Change,
				now,
				now,
			).
			Suffix("RETURNING id, created_at, updated_at")

		sql, args, err := orderInsert.ToSql()
		if err != nil {
			return err
		}

		if err := tx.QueryRow(ctx, sql, args...).Scan(&orderID, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return err
		}

		order.ID = uint64(orderID)

		itemsInsert := or.db.QueryBuilder.
			Insert("order_items").
			Columns(
				"order_id",
				"item_id",
				"item_name",
				"item_category_id",
				"item_price",
				"prep_time_seconds",
				"quantity",
				"order_price",
				"status",
				"created_at",
				"updated_at",
			)
		for i := range order.Items {
			order.Items[i].OrderID = order.ID

			if order.Items[i].Quantity <= 0 {
				return fmt.Errorf("order item quantity must be more zero")
			}

			itemsInsert = itemsInsert.Values(
				orderID,
				int64(order.Items[i].ItemID),
				order.Items[i].ItemName,
				int64(order.Items[i].ItemCategoryID),
				order.Items[i].ItemPrice,
				order.Items[i].PrepTimeSeconds,
				int32(order.Items[i].Quantity),
				order.Items[i].OrderPrice,
				string(order.Items[i].Status),
				now,
				now,
			)
		}

		itemsInsert = itemsInsert.Suffix("RETURNING id, created_at, updated_at")

		sql, args, err = itemsInsert.ToSql()
		if err != nil {
			return err
		}

		rows, err := tx.Query(ctx, sql, args...)
		if err != nil {
			return err
		}
		defer rows.Close()

		idx := 0
		for rows.Next() {
			var itemRowID int64
			var createdAt, updatedAt time.Time

			if err := rows.Scan(&itemRowID, &createdAt, &updatedAt); err != nil {
				return err
			}

			order.Items[idx].ID = uint64(itemRowID)
			order.Items[idx].CreatedAt = createdAt
			order.Items[idx].UpdatedAt = updatedAt
			idx++
		}
		if err := rows.Err(); err != nil {
			return err
		}

		if idx != len(order.Items) {
			return fmt.Errorf("unexpected number of returned order_items: got %d, want %d", idx, len(order.Items))
		}

		outboxInsert := or.db.QueryBuilder.
			Insert("outbox_events").
			Columns(
				"event_type",
				"event_key",
				"payload",
				"status",
				"attempts",
				"last_error",
				"created_at",
				"available_at",
			)

		for i := range order.Items {
			payload, err := json.Marshal(domain.CookTaskRequested{
				OrderID:         order.ID,
				OrderItemID:     order.Items[i].ID,
				ItemID:          order.Items[i].ItemID,
				CategoryID:      order.Items[i].ItemCategoryID,
				PrepTimeSeconds: order.Items[i].PrepTimeSeconds,
				Quantity:        order.Items[i].Quantity,
			})
			if err != nil {
				return err
			}

			outboxInsert = outboxInsert.Values(
				domain.OutboxEventCookTaskRequested,
				fmt.Sprintf("order:%d", order.ID),
				payload,
				"pending",
				0,
				"",
				now,
				now,
			)
		}

		sql, args, err = outboxInsert.ToSql()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (or *OrderRepository) GetByIDWithItems(ctx context.Context, id uint64) (*domain.Order, error) {
	orderID := int64(id)

	var order domain.Order

	orderQuery := or.db.QueryBuilder.
		Select(
			"id",
			"user_id",
			"menu_id",
			"status",
			"total_amount",
			"paid_amount",
			"change_amount",
			"created_at",
			"updated_at",
		).
		From("orders").
		Where(squirrel.Eq{"id": orderID}).
		Limit(1)

	sql, args, err := orderQuery.ToSql()
	if err != nil {
		return nil, err
	}

	var (
		dbID   int64
		userID int64
		menuID int64
		status string
	)

	if err := or.db.QueryRow(ctx, sql, args...).Scan(
		&dbID,
		&userID,
		&menuID,
		&status,
		&order.Total,
		&order.Paid,
		&order.Change,
		&order.CreatedAt,
		&order.UpdatedAt,
	); err != nil {
		return nil, err
	}

	order.ID = uint64(dbID)
	order.UserID = uint64(userID)
	order.MenuID = uint64(menuID)
	order.Status = domain.OrderStatus(status)

	itemsQuery := or.db.QueryBuilder.
		Select(
			"id",
			"order_id",
			"item_id",
			"item_name",
			"item_category_id",
			"item_price",
			"prep_time_seconds",
			"quantity",
			"order_price",
			"status",
			"created_at",
			"updated_at",
		).
		From("order_items").
		Where(squirrel.Eq{"order_id": orderID}).
		OrderBy("id ASC")

	sql, args, err = itemsQuery.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := or.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.OrderItem, 0, 8)

	for rows.Next() {
		var it domain.OrderItem

		var (
			itemRowID   int64
			itemOrderID int64
			itemID      int64
			categoryID  int64
			quantity    int64
			itemStatus  string
		)

		if err := rows.Scan(
			&itemRowID,
			&itemOrderID,
			&itemID,
			&it.ItemName,
			&categoryID,
			&it.ItemPrice,
			&it.PrepTimeSeconds,
			&quantity,
			&it.OrderPrice,
			&itemStatus,
			&it.CreatedAt,
			&it.UpdatedAt,
		); err != nil {
			return nil, err
		}

		it.ID = uint64(itemRowID)
		it.OrderID = uint64(itemOrderID)
		it.ItemID = uint64(itemID)
		it.ItemCategoryID = uint64(categoryID)
		it.Quantity = uint64(quantity)
		it.Status = domain.OrderItemStatus(itemStatus)

		items = append(items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	order.Items = items

	return &order, nil
}

func (or *OrderRepository) ListByUserID(ctx context.Context, userID uint64, offset, limit int) ([]domain.Order, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	dbUserID := int64(userID)

	q := or.db.QueryBuilder.
		Select(
			"id",
			"user_id",
			"menu_id",
			"status",
			"total_amount",
			"paid_amount",
			"change_amount",
			"created_at",
			"updated_at",
		).
		From("orders").
		Where(squirrel.Eq{"user_id": dbUserID}).
		OrderBy("created_at DESC").
		Offset(uint64(offset)).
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

	orders := make([]domain.Order, 0, limit)

	for rows.Next() {
		var order domain.Order

		var (
			id     int64
			userID int64
			menuID int64
			status string
		)

		if err := rows.Scan(
			&id,
			&userID,
			&menuID,
			&status,
			&order.Total,
			&order.Paid,
			&order.Change,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, err
		}

		order.ID = uint64(id)
		order.UserID = uint64(userID)
		order.MenuID = uint64(menuID)
		order.Status = domain.OrderStatus(status)

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (or *OrderRepository) ListAll(ctx context.Context, filter storage.OrderFilter) ([]domain.Order, error) {
	limit := filter.Limit
	offset := filter.Offset
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	q := or.db.QueryBuilder.
		Select(
			"id",
			"user_id",
			"menu_id",
			"status",
			"total_amount",
			"paid_amount",
			"change_amount",
			"created_at",
			"updated_at",
		).
		From("orders").
		OrderBy("created_at DESC").
		Offset(uint64(offset)).
		Limit(uint64(limit))

	if filter.UserID != 0 {
		q = q.Where(squirrel.Eq{"user_id": int64(filter.UserID)})
	}

	if filter.Status != nil {
		q = q.Where(squirrel.Eq{"status": string(*filter.Status)})
	}

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := or.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := make([]domain.Order, 0, limit)

	for rows.Next() {
		var order domain.Order

		var (
			id     int64
			userID int64
			menuID int64
			status string
		)

		if err := rows.Scan(
			&id,
			&userID,
			&menuID,
			&status,
			&order.Total,
			&order.Paid,
			&order.Change,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, err
		}

		order.ID = uint64(id)
		order.UserID = uint64(userID)
		order.MenuID = uint64(menuID)
		order.Status = domain.OrderStatus(status)

		orders = append(orders, order)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil
}

func (or *OrderRepository) ApplyCookDone(ctx context.Context, orderID, orderItemID uint64, cookedAt time.Time) (bool, error) {
	var orderBecameReady bool

	err := pgx.BeginFunc(ctx, or.db, func(tx pgx.Tx) error {
		now := time.Now().UTC()

		itemUpdate := or.db.QueryBuilder.
			Update("order_items").
			Set("status", string(domain.OrderItemStatusReady)).
			Set("updated_at", now).
			Set("ready_at", cookedAt.UTC()).
			Where(squirrel.Eq{"order_id": int64(orderID)}).
			Where(squirrel.Eq{"id": int64(orderItemID)}).
			Where(squirrel.NotEq{"status": string(domain.OrderItemStatusReady)})

		sql, args, err := itemUpdate.ToSql()
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, sql, args...)
		if err != nil {
			return err
		}

		sqlOrder := "UPDATE orders SET status = $2, updated_at = $3 WHERE id = $1 AND status <> $2 AND NOT EXISTS (SELECT 1 FROM order_items WHERE order_id = $1 AND status <> $2)"
		ct, err := tx.Exec(ctx, sqlOrder, int64(orderID), string(domain.OrderStatusReady), now)
		if err != nil {
			return err
		}
		orderBecameReady = ct.RowsAffected() > 0

		return nil
	})
	if err != nil {
		return false, err
	}

	return orderBecameReady, nil
}
