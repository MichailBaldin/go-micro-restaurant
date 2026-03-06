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