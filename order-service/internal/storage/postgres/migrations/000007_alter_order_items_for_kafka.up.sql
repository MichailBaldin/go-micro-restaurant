-- Extend order_items snapshot for kitchen orchestration.

ALTER TABLE order_items
ADD COLUMN IF NOT EXISTS prep_time_seconds BIGINT NOT NULL DEFAULT 0;

ALTER TABLE order_items
ADD COLUMN IF NOT EXISTS ready_at TIMESTAMPTZ;

-- Expand status set: pending -> cooking -> ready (or failed).
ALTER TABLE order_items
DROP CONSTRAINT IF EXISTS chk_order_items_status;

ALTER TABLE order_items
ADD CONSTRAINT chk_order_items_status CHECK (
    status IN (
        'pending',
        'cooking',
        'ready',
        'failed'
    )
);

-- Helpful for consumers updating by (order_id, id).
CREATE INDEX IF NOT EXISTS idx_order_items_order_id_id ON order_items (order_id, id);