CREATE TABLE IF NOT EXISTS menu_items (
    id BIGSERIAL PRIMARY KEY,
    menu_id BIGINT NOT NULL REFERENCES menus (id) ON DELETE CASCADE,
    item_id BIGINT NOT NULL REFERENCES items (id) ON DELETE RESTRICT,
    price NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    is_available BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_menu_items_menu_item UNIQUE (menu_id, item_id)
);

CREATE INDEX IF NOT EXISTS idx_menu_items_menu_id ON menu_items (menu_id);

CREATE INDEX IF NOT EXISTS idx_menu_items_item_id ON menu_items (item_id);

CREATE INDEX IF NOT EXISTS idx_menu_items_is_available ON menu_items (is_available);

-- Now that menus exists, add the FK for orders.menu_id (created earlier).
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM   pg_constraint
        WHERE  conname = 'fk_orders_menu_id'
    ) THEN
        ALTER TABLE orders
            ADD CONSTRAINT fk_orders_menu_id
            FOREIGN KEY (menu_id) REFERENCES menus(id) ON DELETE RESTRICT;

END IF;

END $$;