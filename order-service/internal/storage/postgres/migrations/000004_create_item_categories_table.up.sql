CREATE TABLE IF NOT EXISTS item_categories (
    id BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_item_categories_name UNIQUE (name)
);

-- Now that item_categories exists, we can safely add the FK on items.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM   pg_constraint
        WHERE  conname = 'fk_items_category_id'
    ) THEN
        ALTER TABLE items
            ADD CONSTRAINT fk_items_category_id
            FOREIGN KEY (category_id) REFERENCES item_categories(id) ON DELETE RESTRICT;
    END IF;
END $$;