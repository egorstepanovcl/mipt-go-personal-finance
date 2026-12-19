-- +goose Up
CREATE TABLE cache_versions (
    name text PRIMARY KEY,
    version bigint NOT NULL DEFAULT 0
);

INSERT INTO cache_versions (name) VALUES ('reports'), ('budgets');

-- +goose Down
DROP TABLE cache_versions;
