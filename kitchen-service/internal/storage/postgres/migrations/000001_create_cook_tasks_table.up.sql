CREATE TABLE IF NOT EXISTS cook_tasks (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL,
    order_item_id BIGINT NOT NULL,
    item_id BIGINT NOT NULL,
    category_id BIGINT NOT NULL,
    prep_time_seconds BIGINT NOT NULL CHECK (prep_time_seconds >= 0),
    quantity BIGINT NOT NULL CHECK (quantity > 0),
    status TEXT NOT NULL,
    worker_id TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ,
    last_error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_cook_tasks_order_item UNIQUE (order_item_id),
    CONSTRAINT chk_cook_tasks_status CHECK (
        status IN (
            'processing',
            'done',
            'failed'
        )
    )
);

CREATE INDEX IF NOT EXISTS idx_cook_tasks_order_id ON cook_tasks (order_id);

CREATE INDEX IF NOT EXISTS idx_cook_tasks_status_started_at ON cook_tasks (status, started_at DESC);