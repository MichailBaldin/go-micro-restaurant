CREATE TABLE IF NOT EXISTS order_items (
    id               BIGSERIAL PRIMARY KEY,
    order_id         BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    item_id          BIGINT NOT NULL,

-- Snapshots for history / audit.
item_name        TEXT   NOT NULL,
    item_category_id BIGINT NOT NULL,
    item_price       NUMERIC(12,2) NOT NULL CHECK (item_price >= 0),

    quantity         INTEGER NOT NULL CHECK (quantity > 0),
    order_price      NUMERIC(12,2) NOT NULL CHECK (order_price >= 0),
    status           TEXT NOT NULL,

    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_order_items_status
        CHECK (status IN ('cooking', 'ready'))
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items (order_id, id);

CREATE INDEX IF NOT EXISTS idx_order_items_status ON order_items (status);

CREATE INDEX IF NOT EXISTS idx_order_items_item_id ON order_items (item_id);

CREATE INDEX IF NOT EXISTS idx_order_items_category_id ON order_items (item_category_id);