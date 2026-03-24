CREATE TABLE IF NOT EXISTS photos (
    id         BIGSERIAL    PRIMARY KEY,
    product_id INTEGER      NOT NULL,
    user_id    INTEGER      NOT NULL,
    file_name  VARCHAR(255) NOT NULL,
    file_data  BYTEA        NOT NULL,
    is_main    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_photos_product_user
    ON photos (product_id, user_id);
