CREATE TABLE IF NOT EXISTS outbox_events (
    id BIGSERIAL PRIMARY KEY,
    event_type TEXT NOT NULL,
    event_key TEXT NOT NULL,
    payload JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at TIMESTAMPTZ
);

ALTER TABLE outbox_events
DROP CONSTRAINT IF EXISTS chk_outbox_events_status;

ALTER TABLE outbox_events
ADD CONSTRAINT chk_outbox_events_status CHECK (
    status IN ('pending', 'sent', 'failed')
);

CREATE INDEX IF NOT EXISTS idx_outbox_events_status_available_at ON outbox_events (status, available_at, id);

CREATE INDEX IF NOT EXISTS idx_outbox_events_event_key ON outbox_events (event_key);