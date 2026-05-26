-- +goose Up
CREATE TABLE IF NOT EXISTS stop_words (
    id BIGSERIAL PRIMARY KEY,
    word VARCHAR(256) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS stop_words;
