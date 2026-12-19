-- +goose Up
CREATE TABLE IF NOT EXISTS shorts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    short_name VARCHAR(10) NOT NULL UNIQUE,
    original_url TEXT NOT NULL,
    redirects BIGINT NOT NULL DEFAULT 0,
    last_redirect_at  TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_shorts_short_name ON shorts (short_name);

-- +goose Down
DROP TABLE IF EXISTS articles;