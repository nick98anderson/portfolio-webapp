-- +goose Up
CREATE TABLE projects (
    id              BIGSERIAL PRIMARY KEY,
    title           TEXT        NOT NULL,
    description     TEXT        NOT NULL,
    github_url      TEXT,
    status          TEXT        NOT NULL DEFAULT 'finished' CHECK (status IN ('in_progress', 'finished')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE projects;



