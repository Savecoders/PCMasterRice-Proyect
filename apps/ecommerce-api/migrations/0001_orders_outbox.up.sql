CREATE TABLE web_orders (
    id uuid PRIMARY KEY,
    status text NOT NULL CHECK (status IN ('PAYMENT_PROCESSING', 'PAID_PENDING_FULFILLMENT'))
);

CREATE TABLE outbox_events (
    event_id uuid PRIMARY KEY,
    event_type text NOT NULL,
    occurred_at timestamptz NOT NULL,
    body bytea NOT NULL,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    published_at timestamptz
);

CREATE INDEX outbox_events_pending ON outbox_events (next_attempt_at, event_id)
    WHERE published_at IS NULL;
