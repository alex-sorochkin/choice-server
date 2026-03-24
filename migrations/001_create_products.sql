CREATE TABLE IF NOT EXISTS products (
    id           BIGSERIAL    PRIMARY KEY,
    code         VARCHAR(64)  NOT NULL UNIQUE,
    name         VARCHAR(255) NOT NULL,
    rate         DOUBLE PRECISION NOT NULL DEFAULT 0,
    last_sync_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    is_moderated BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_products_code ON products (code);
