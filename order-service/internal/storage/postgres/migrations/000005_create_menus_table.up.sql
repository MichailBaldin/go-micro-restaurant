CREATE TABLE IF NOT EXISTS menus (
    id BIGSERIAL PRIMARY KEY,
    kind TEXT NOT NULL,
    subkind TEXT NOT NULL DEFAULT '',
    name TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_menus_kind CHECK (
        kind IN ('main', 'breakfast', 'other')
    )
);

-- Fast lookup for kind/subkind.
CREATE INDEX IF NOT EXISTS idx_menus_kind_subkind ON menus (kind, subkind);

-- Enforce at most one active menu per (kind, subkind).
CREATE UNIQUE INDEX IF NOT EXISTS uq_menus_one_active ON menus (kind, subkind)
WHERE
    is_active = true;