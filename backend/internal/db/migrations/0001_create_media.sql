-- +goose Up
-- The media table: one row per book or movie.
CREATE TABLE media (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT        NOT NULL,
    type       TEXT        NOT NULL CHECK (type IN ('book', 'movie')),
    status     TEXT        NOT NULL DEFAULT 'want' CHECK (status IN ('want', 'in_progress', 'finished')),
    rating     INT         CHECK (rating BETWEEN 1 AND 5), -- NULL = not rated yet
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE media;
