CREATE TABLE IF NOT EXISTS orders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    menu_id BIGINT NOT NULL REFERENCES menus (id) ON DELETE RESTRICT,
    status TEXT NOT NULL,
    total_amount NUMERIC(12, 2) NOT NULL CHECK (total_amount >= 0),
    paid_amount NUMERIC(12, 2) NOT NULL CHECK (paid_amount >= 0),
    change_amount NUMERIC(12, 2) NOT NULL CHECK (change_amount >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_orders_status CHECK (
        status IN ('in_progress', 'ready')
    )
);

CREATE INDEX IF NOT EXISTS idx_orders_user_id_created_at ON orders (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_status_created_at ON orders (status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_orders_menu_id ON orders (menu_id);