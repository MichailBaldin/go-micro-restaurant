package repository

import (
	"context"
	"fmt"
	"time"

	"order-service/internal/domain"
	"order-service/internal/storage/postgres"

	"github.com/Masterminds/squirrel"
)

type ItemRepository struct {
	db *postgres.PostgresDB
}

func NewItemRepository(db *postgres.PostgresDB) *ItemRepository {
	return &ItemRepository{
		db: db,
	}
}

func (ir *ItemRepository) Create(ctx context.Context, item *domain.Item) error {
	if item == nil {
		return fmt.Errorf("item is nil")
	}

	now := time.Now().UTC()

	q := ir.db.QueryBuilder.
		Insert("items").
		Columns(
			"category_id",
			"name",
			"description",
			"price",
			"is_active",
			"prep_time_seconds",
			"created_at",
			"updated_at",
		).
		Values(
			int64(item.CategoryID),
			item.Name,
			item.Description,
			item.Price,
			item.IsActive,
			int64(item.PreparationTime/time.Second),
			now,
			now,
		).
		Suffix("RETURNING id, created_at, updated_at")

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	var id int64
	if err := ir.db.QueryRow(ctx, sql, args...).Scan(&id, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return err
	}

	item.ID = uint64(id)
	return nil
}

func (ir *ItemRepository) GetByID(ctx context.Context, id uint64) (*domain.Item, error) {
	dbID := int64(id)

	q := ir.db.QueryBuilder.
		Select(
			"id",
			"category_id",
			"name",
			"description",
			"price",
			"is_active",
			"prep_time_seconds",
			"created_at",
			"updated_at",
		).
		From("items").
		Where(squirrel.Eq{"id": dbID}).
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	var (
		item        domain.Item
		rowID       int64
		categoryID  int64
		prepSeconds int64
	)

	err = ir.db.QueryRow(ctx, sql, args...).Scan(
		&rowID,
		&categoryID,
		&item.Name,
		&item.Description,
		&item.Price,
		&item.Price,
		&item.IsActive,
		&prepSeconds,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	item.ID = uint64(rowID)
	item.CategoryID = uint64(categoryID)
	item.PreparationTime = time.Duration(prepSeconds) * time.Second

	return &item, nil
}

func (ir *ItemRepository) Update(ctx context.Context, item *domain.Item) error {
	if item == nil {
		return fmt.Errorf("item is nil")
	}
	if item.ID == 0 {
		return fmt.Errorf("item.ID is required")
	}

	now := time.Now().UTC()

	dbID := int64(item.ID)
	dbCategoryID := int64(item.CategoryID)

	q := ir.db.QueryBuilder.
		Update("items").
		Set("category_id", dbCategoryID).
		Set("name", item.Name).
		Set("description", item.Description).
		Set("price", item.Price).
		Set("is_active", item.IsActive).
		Set("prep_time_seconds", int64(item.PreparationTime)).
		Set("updated_at", now).
		Where(squirrel.Eq{"id": dbID}).
		Suffix("RETURNING updated_at")

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	if err := ir.db.QueryRow(ctx, sql, args...).Scan(&item.UpdatedAt); err != nil {
		return err
	}

	return nil
}

func (ir *ItemRepository) List(ctx context.Context, offset, limit int) ([]domain.Item, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	q := ir.db.QueryBuilder.
		Select(
			"id",
			"category_id",
			"name",
			"description",
			"price",
			"is_active",
			"prep_time_seconds",
			"created_at",
			"updated_at",
		).
		From("items").
		OrderBy("id ASC").
		Offset(uint64(offset)).
		Limit(uint64(limit))

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := ir.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.Item, 0, limit)

	for rows.Next() {
		var it domain.Item

		var (
			id          int64
			categoryID  int64
			prepSeconds int64
		)

		if err := rows.Scan(
			&id,
			&categoryID,
			&it.Name,
			&it.Description,
			&it.Price,
			&it.IsActive,
			&prepSeconds,
			&it.CreatedAt,
			&it.UpdatedAt,
		); err != nil {
			return nil, err
		}

		it.ID = uint64(id)
		it.CategoryID = uint64(categoryID)
		it.PreparationTime = time.Duration(prepSeconds) * time.Second

		items = append(items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

type ItemCategoryRepository struct {
	db *postgres.PostgresDB
}

func NewItemCategoryRepository(db *postgres.PostgresDB) *ItemCategoryRepository {
	return &ItemCategoryRepository{
		db: db,
	}
}

func (icr *ItemCategoryRepository) Create(ctx context.Context, category *domain.ItemCategory) error {
	if category == nil {
		return fmt.Errorf("category is nil")
	}

	now := time.Now().UTC()

	q := icr.db.QueryBuilder.
		Insert("item_categories").
		Columns(
			"name",
			"created_at",
			"updated_at",
		).
		Values(
			category.Name,
			now,
			now,
		).
		Suffix("RETURNING id, created_at, updated_at")

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	var id int64
	if err := icr.db.QueryRow(ctx, sql, args...).Scan(&id, &category.CreatedAt, &category.UpdatedAt); err != nil {
		return err
	}

	category.ID = uint64(id)
	return nil
}

func (icr *ItemCategoryRepository) GetByID(ctx context.Context, id uint64) (*domain.ItemCategory, error) {
	dbID := int64(id)

	q := icr.db.QueryBuilder.
		Select(
			"id",
			"name",
			"created_at",
			"updated_at",
		).
		From("item_categories").
		Where(squirrel.Eq{"id": dbID}).
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	var category domain.ItemCategory
	var rowID int64

	if err := icr.db.QueryRow(ctx, sql, args...).Scan(
		&rowID,
		&category.Name,
		&category.CreatedAt,
		&category.UpdatedAt,
	); err != nil {
		return nil, err
	}

	category.ID = uint64(rowID)
	return &category, nil
}

func (icr *ItemCategoryRepository) Update(ctx context.Context, category *domain.ItemCategory) error {
	if category == nil {
		return fmt.Errorf("category is nil")
	}
	if category.ID == 0 {
		return fmt.Errorf("category.ID is required")
	}

	now := time.Now().UTC()
	dbID := int64(category.ID)

	q := icr.db.QueryBuilder.
		Update("item_categories").
		Set("name", category.Name).
		Set("updated_at", now).
		Where(squirrel.Eq{"id": dbID}).
		Suffix("RETURNING updated_at")

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	if err := icr.db.QueryRow(ctx, sql, args...).Scan(&category.UpdatedAt); err != nil {
		return err
	}

	return nil
}

func (icr *ItemCategoryRepository) ListAll(ctx context.Context) ([]domain.ItemCategory, error) {
	q := icr.db.QueryBuilder.
		Select(
			"id",
			"name",
			"created_at",
			"updated_at",
		).
		From("item_categories").
		OrderBy("id ASC")

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := icr.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]domain.ItemCategory, 0, 16)

	for rows.Next() {
		var category domain.ItemCategory
		var id int64

		if err := rows.Scan(
			&id,
			&category.Name,
			&category.CreatedAt,
			&category.UpdatedAt,
		); err != nil {
			return nil, err
		}

		category.ID = uint64(id)
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}
