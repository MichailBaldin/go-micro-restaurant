INSERT INTO item_categories (name)
VALUES
    ('Pizza'),
    ('Salad'),
    ('Soup'),
    ('Drink'),
    ('Dessert')
ON CONFLICT (name) DO NOTHING;
