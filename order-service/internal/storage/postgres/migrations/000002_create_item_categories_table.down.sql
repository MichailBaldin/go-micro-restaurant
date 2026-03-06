ALTER TABLE IF EXISTS items
DROP CONSTRAINT IF EXISTS fk_items_category_id;

DROP TABLE IF EXISTS item_categories;