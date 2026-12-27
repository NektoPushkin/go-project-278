-- +goose Up
CREATE TABLE IF NOT EXISTS shorts_visits (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    link_id BIGINT NOT NULL REFERENCES shorts (id) ON DELETE CASCADE,
    ip VARCHAR(256) NOT NULL, 
    user_agent VARCHAR(256) NOT NULL, 
    referer VARCHAR(256), 
    status INT NOT NULL, 
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_shorts_visits_link_id ON shorts_visits (link_id);

-- +goose Down
DROP TABLE IF EXISTS shorts_visits;