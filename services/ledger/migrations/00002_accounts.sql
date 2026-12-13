-- +goose Up
CREATE TABLE accounts (
    login text PRIMARY KEY,
    password_hash bytea NOT NULL
);

-- +goose Down
DROP TABLE accounts;
