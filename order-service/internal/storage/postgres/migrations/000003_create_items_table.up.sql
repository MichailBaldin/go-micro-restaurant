CREATE TABLE IF NOT EXISTS items (
    id BIGSERIAL PRIMARY KEY,
    category_id BIGINT NOT NULL REFERENCES item_categories (id) ON DELETE RESTRICT,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    is_active BOOLEAN NOT NULL DEFAULT true,
    prep_time_seconds INTEGER NOT NULL DEFAULT 0 CHECK (prep_time_seconds >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_items_category_id ON items (category_id);

CREATE INDEX IF NOT EXISTS idx_items_is_active ON items (is_active);

CREATE INDEX IF NOT EXISTS idx_items_name ON items (name);