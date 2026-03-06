DROP INDEX IF EXISTS idx_order_items_order_id_id;

ALTER TABLE order_items
DROP CONSTRAINT IF EXISTS chk_order_items_status;

ALTER TABLE order_items
ADD CONSTRAINT chk_order_items_status CHECK (
    status IN ('cooking', 'ready')
);

ALTER TABLE order_items DROP COLUMN IF EXISTS prep_time_seconds;

ALTER TABLE order_items DROP COLUMN IF EXISTS ready_at;