package repository

import (
	"context"
	"fmt"
	"sort"
	"time"

	"order-service/internal/domain"
	"order-service/internal/storage"
	"order-service/internal/storage/postgres"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type MenuReadRepository struct {
	db *postgres.PostgresDB
}

func NewMenuReadRepository(db *postgres.PostgresDB) *MenuReadRepository {
	return &MenuReadRepository{
		db: db,
	}
}

func (mr *MenuReadRepository) GetActiveMenuAggregate(
	ctx context.Context,
	kind domain.MenuKind,
	subkind string,
) (*storage.MenuAggregate, error) {
	menuQ := mr.db.QueryBuilder.
		Select(
			"id",
			"kind",
			"subkind",
			"name",
			"is_active",
			"created_at",
			"updated_at",
		).
		From("menus").
		Where(squirrel.Eq{
			"kind":      string(kind),
			"subkind":   subkind,
			"is_active": true,
		}).
		Limit(1)

	sql, args, err := menuQ.ToSql()
	if err != nil {
		return nil, err
	}

	var agg storage.MenuAggregate
	var (
		menuID int64
		k      string
	)

	if err := mr.db.QueryRow(ctx, sql, args...).Scan(
		&menuID,
		&k,
		&agg.Menu.Subkind,
		&agg.Menu.Name,
		&agg.Menu.IsActive,
		&agg.Menu.CreatedAt,
		&agg.Menu.UpdatedAt,
	); err != nil {
		return nil, err
	}

	agg.Menu.ID = uint64(menuID)
	agg.Menu.Kind = domain.MenuKind(k)

	itemsQ := mr.db.QueryBuilder.
		Select(
			// menu_items
			"mi.id",
			"mi.menu_id",
			"mi.item_id",
			"mi.price",
			"mi.is_available",
			"mi.created_at",
			"mi.updated_at",

			// items
			"i.id",
			"i.category_id",
			"i.name",
			"i.description",
			"i.price",
			"i.is_active",
			"i.prep_time_seconds",
			"i.created_at",
			"i.updated_at",

			// item_categories
			"c.id",
			"c.name",
			"c.created_at",
			"c.updated_at",
		).
		From("menu_items mi").
		Join("items i ON i.id = mi.item_id").
		Join("item_categories c ON c.id = i.category_id").
		Where(squirrel.Eq{"mi.menu_id": menuID}).
		OrderBy("c.id ASC", "i.id ASC")

	sql, args, err = itemsQ.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := mr.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	catByID := make(map[uint64]domain.ItemCategory, 16)
	agg.Items = make([]storage.MenuAggregateItem, 0, 64)

	for rows.Next() {
		var it storage.MenuAggregateItem

		// menu_items ids
		var (
			menuItemID int64
			menuID2    int64
			itemID     int64
		)

		// items ids
		var (
			itemID2     int64
			categoryID  int64
			prepSeconds int32
		)

		// category ids
		var (
			catID int64
		)

		if err := rows.Scan(
			// menu_items
			&menuItemID,
			&menuID2,
			&itemID,
			&it.MenuItem.Price,
			&it.MenuItem.IsAvailable,
			&it.MenuItem.CreatedAt,
			&it.MenuItem.UpdatedAt,

			// items
			&itemID2,
			&categoryID,
			&it.Item.Name,
			&it.Item.Description,
			&it.Item.Price,
			&it.Item.IsActive,
			&prepSeconds,
			&it.Item.CreatedAt,
			&it.Item.UpdatedAt,

			// item_categories
			&catID,
			&it.Category.Name,
			&it.Category.CreatedAt,
			&it.Category.UpdatedAt,
		); err != nil {
			return nil, err
		}

		it.MenuItem.ID = uint64(menuItemID)
		it.MenuItem.MenuID = uint64(menuID2)
		it.MenuItem.ItemID = uint64(itemID)

		it.Item.ID = uint64(itemID2)
		it.Item.CategoryID = uint64(categoryID)
		it.Item.PreparationTime = time.Duration(prepSeconds) * time.Second

		it.Category.ID = uint64(catID)

		catByID[it.Category.ID] = it.Category

		agg.Items = append(agg.Items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	agg.Categories = make([]domain.ItemCategory, 0, len(catByID))
	for _, c := range catByID {
		agg.Categories = append(agg.Categories, c)
	}

	sort.Slice(agg.Categories, func(i, j int) bool {
		return agg.Categories[i].ID < agg.Categories[j].ID
	})

	return &agg, nil
}

type MenuRepository struct {
	db *postgres.PostgresDB
}

func NewMenuRepository(db *postgres.PostgresDB) *MenuRepository {
	return &MenuRepository{
		db: db,
	}
}

func (mr *MenuRepository) Create(ctx context.Context, menu *domain.Menu) error {
	if menu == nil {
		return fmt.Errorf("menu is nil")
	}

	now := time.Now().UTC()

	q := mr.db.QueryBuilder.
		Insert("menus").
		Columns(
			"kind",
			"subkind",
			"name",
			"is_active",
			"created_at",
			"updated_at",
		).
		Values(
			string(menu.Kind),
			menu.Subkind,
			menu.Name,
			menu.IsActive,
			now,
			now,
		).
		Suffix("RETURNING id, created_at, updated_at")

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	var id int64
	if err := mr.db.QueryRow(ctx, sql, args...).Scan(&id, &menu.CreatedAt, &menu.UpdatedAt); err != nil {
		return err
	}

	menu.ID = uint64(id)
	return nil
}

func (mr *MenuRepository) GetByID(ctx context.Context, id uint64) (*domain.Menu, error) {
	dbID := int64(id)

	q := mr.db.QueryBuilder.
		Select(
			"id",
			"kind",
			"subkind",
			"name",
			"is_active",
			"created_at",
			"updated_at",
		).
		From("menus").
		Where(squirrel.Eq{"id": dbID}).
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	var (
		menu  domain.Menu
		rowID int64
		kind  string
	)

	if err := mr.db.QueryRow(ctx, sql, args...).Scan(
		&rowID,
		&kind,
		&menu.Subkind,
		&menu.Name,
		&menu.IsActive,
		&menu.CreatedAt,
		&menu.UpdatedAt,
	); err != nil {
		return nil, err
	}

	menu.ID = uint64(rowID)
	menu.Kind = domain.MenuKind(kind)

	return &menu, nil
}

func (mr *MenuRepository) Update(ctx context.Context, menu *domain.Menu) error {
	if menu == nil {
		return fmt.Errorf("menu is nil")
	}
	if menu.ID == 0 {
		return fmt.Errorf("menu.ID is required")
	}

	now := time.Now().UTC()
	dbID := int64(menu.ID)

	q := mr.db.QueryBuilder.
		Update("menus").
		Set("name", menu.Name).
		Set("subkind", menu.Subkind).
		Set("is_active", menu.IsActive).
		Set("updated_at", now).
		Where(squirrel.Eq{"id": dbID}).
		Suffix("RETURNING updated_at")

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	if err := mr.db.QueryRow(ctx, sql, args...).Scan(&menu.UpdatedAt); err != nil {
		return err
	}

	return nil
}

func (mr *MenuRepository) Activate(ctx context.Context, id uint64) error {
	dbID := int64(id)

	return pgx.BeginFunc(ctx, mr.db, func(tx pgx.Tx) error {
		selectQ := mr.db.QueryBuilder.
			Select("kind", "subkind").
			From("menus").
			Where(squirrel.Eq{"id": dbID}).
			Limit(1)

		sql, args, err := selectQ.ToSql()
		if err != nil {
			return err
		}

		var kind string
		var subkind string
		if err := tx.QueryRow(ctx, sql, args...).Scan(&kind, &subkind); err != nil {
			return err
		}

		now := time.Now().UTC()

		deactivateQ := mr.db.QueryBuilder.
			Update("menus").
			Set("is_active", false).
			Set("updated_at", now).
			Where(squirrel.Eq{
				"kind":    kind,
				"subkind": subkind,
			})

		sql, args, err = deactivateQ.ToSql()
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			return err
		}

		activateQ := mr.db.QueryBuilder.
			Update("menus").
			Set("is_active", true).
			Set("updated_at", now).
			Where(squirrel.Eq{"id": dbID})

		sql, args, err = activateQ.ToSql()
		if err != nil {
			return err
		}

		ct, err := tx.Exec(ctx, sql, args...)
		if err != nil {
			return err
		}

		if ct.RowsAffected() == 0 {
			return fmt.Errorf("menu not found: id=%d", id)
		}

		return nil
	})
}

func (mr *MenuRepository) List(ctx context.Context, offset, limit int) ([]domain.Menu, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	q := mr.db.QueryBuilder.
		Select(
			"id",
			"kind",
			"subkind",
			"name",
			"is_active",
			"created_at",
			"updated_at",
		).
		From("menus").
		OrderBy("created_at DESC").
		Offset(uint64(offset)).
		Limit(uint64(limit))

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := mr.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	menus := make([]domain.Menu, 0, limit)

	for rows.Next() {
		var menu domain.Menu

		var (
			id   int64
			kind string
		)

		if err := rows.Scan(
			&id,
			&kind,
			&menu.Subkind,
			&menu.Name,
			&menu.IsActive,
			&menu.CreatedAt,
			&menu.UpdatedAt,
		); err != nil {
			return nil, err
		}

		menu.ID = uint64(id)
		menu.Kind = domain.MenuKind(kind)

		menus = append(menus, menu)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return menus, nil
}

type MenuItemRepository struct {
	db *postgres.PostgresDB
}

func NewMenuItemRepository(db *postgres.PostgresDB) *MenuItemRepository {
	return &MenuItemRepository{
		db: db,
	}
}

func (mr *MenuItemRepository) Upsert(ctx context.Context, mi *domain.MenuItem) error {
	if mi == nil {
		return fmt.Errorf("menu item is nil")
	}
	if mi.MenuID == 0 || mi.ItemID == 0 {
		return fmt.Errorf("menu_id and item_id are required")
	}

	now := time.Now().UTC()

	q := mr.db.QueryBuilder.
		Insert("menu_items").
		Columns(
			"menu_id",
			"item_id",
			"price",
			"is_available",
			"created_at",
			"updated_at",
		).
		Values(
			int64(mi.MenuID),
			int64(mi.ItemID),
			mi.Price,
			mi.IsAvailable,
			now,
			now,
		).
		Suffix(`
			ON CONFLICT (menu_id, item_id)
			DO UPDATE SET
				price = EXCLUDED.price,
				is_available = EXCLUDED.is_available,
				updated_at = EXCLUDED.updated_at
			RETURNING id, created_at, updated_at
		`)

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	var id int64
	if err := mr.db.QueryRow(ctx, sql, args...).Scan(&id, &mi.CreatedAt, &mi.UpdatedAt); err != nil {
		return err
	}

	mi.ID = uint64(id)
	return nil
}

func (mr *MenuItemRepository) GetByMenuAndItem(ctx context.Context, menuID, itemID uint64) (*domain.MenuItem, error) {
	q := mr.db.QueryBuilder.
		Select(
			"id",
			"menu_id",
			"item_id",
			"price",
			"is_available",
			"created_at",
			"updated_at",
		).
		From("menu_items").
		Where(squirrel.Eq{
			"menu_id": int64(menuID),
			"item_id": int64(itemID),
		}).
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	var mi domain.MenuItem
	var (
		id  int64
		mID int64
		iID int64
	)

	if err := mr.db.QueryRow(ctx, sql, args...).Scan(
		&id,
		&mID,
		&iID,
		&mi.Price,
		&mi.IsAvailable,
		&mi.CreatedAt,
		&mi.UpdatedAt,
	); err != nil {
		return nil, err
	}

	mi.ID = uint64(id)
	mi.MenuID = uint64(mID)
	mi.ItemID = uint64(iID)

	return &mi, nil
}

func (mr *MenuItemRepository) ListByMenuID(ctx context.Context, menuID uint64, offset, limit int) ([]domain.MenuItem, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	q := mr.db.QueryBuilder.
		Select(
			"id",
			"menu_id",
			"item_id",
			"price",
			"is_available",
			"created_at",
			"updated_at",
		).
		From("menu_items").
		Where(squirrel.Eq{"menu_id": int64(menuID)}).
		OrderBy("id ASC").
		Offset(uint64(offset)).
		Limit(uint64(limit))

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := mr.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.MenuItem, 0, limit)

	for rows.Next() {
		var mi domain.MenuItem

		var (
			id  int64
			mID int64
			iID int64
		)

		if err := rows.Scan(
			&id,
			&mID,
			&iID,
			&mi.Price,
			&mi.IsAvailable,
			&mi.CreatedAt,
			&mi.UpdatedAt,
		); err != nil {
			return nil, err
		}

		mi.ID = uint64(id)
		mi.MenuID = uint64(mID)
		mi.ItemID = uint64(iID)

		items = append(items, mi)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (mr *MenuItemRepository) DeleteByMenuAndItem(ctx context.Context, menuID, itemID uint64) error {
	q := mr.db.QueryBuilder.
		Delete("menu_items").
		Where(squirrel.Eq{
			"menu_id": int64(menuID),
			"item_id": int64(itemID),
		})

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	ct, err := mr.db.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}

	if ct.RowsAffected() == 0 {
		return fmt.Errorf("menu_item not found")
	}

	return nil
}

func (mr *MenuItemRepository) UpdateByMenuAndItem(ctx context.Context, menuID, itemID uint64) error {
	now := time.Now().UTC()

	q := mr.db.QueryBuilder.
		Update("menu_items").
		Set("is_available", true).
		Set("updated_at", now).
		Where(squirrel.Eq{
			"menu_id": int64(menuID),
			"item_id": int64(itemID),
		})

	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}

	ct, err := mr.db.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}

	if ct.RowsAffected() == 0 {
		return fmt.Errorf("menu_item not found")
	}

	return nil
}
