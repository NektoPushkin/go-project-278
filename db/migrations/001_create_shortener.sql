-- +goose Up
CREATE TABLE IF NOT EXISTS shorts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    short_name VARCHAR(32) NOT NULL UNIQUE,
    original_url TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_shorts_short_name ON shorts (short_name);

-- +goose Down
DROP TABLE IF EXISTS shorts;