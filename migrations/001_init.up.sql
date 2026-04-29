CREATE TYPE payment_status AS ENUM ('pending','succeeded','failed','refunded','canceled');

CREATE TABLE orders (
    id              TEXT PRIMARY KEY,
    description     TEXT NOT NULL,
    amount          BIGINT NOT NULL,
    currency        TEXT NOT NULL,
    customer_email  TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at         TIMESTAMPTZ
);

CREATE TABLE payments (
    id                    TEXT PRIMARY KEY,
    order_id              TEXT NOT NULL REFERENCES orders(id),
    provider              TEXT NOT NULL,
    provider_session_id   TEXT,
    provider_payment_id   TEXT,
    amount                BIGINT NOT NULL,
    currency              TEXT NOT NULL,
    status                payment_status NOT NULL DEFAULT 'pending',
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_provider_session ON payments(provider, provider_session_id);

CREATE TABLE webhook_events (
    id            BIGSERIAL PRIMARY KEY,
    provider      TEXT NOT NULL,
    event_id      TEXT NOT NULL,
    event_type    TEXT NOT NULL,
    payload       JSONB NOT NULL,
    processed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(provider, event_id)
);
