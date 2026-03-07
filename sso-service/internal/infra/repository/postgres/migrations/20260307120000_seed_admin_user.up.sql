INSERT INTO users (name, email, password, role)
VALUES (
    'admin',
    'admin@test.com',
    '$2y$10$CZKMqaqC7HH93BBL9PM.a.cQmRcRutDRAOfv/LtDuAoH/UUzA4dHq',
    'admin'
)
ON CONFLICT (email) DO NOTHING;
