-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS login_users (
    id              SERIAL    PRIMARY KEY,
    user_id         INT       NOT NULL UNIQUE REFERENCES users(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    username        TEXT      NOT NULL,
    password_hash   TEXT      NOT NULL,
    created_at      TIMESTAMP NOT NULL DEFAULT (now()),
    updated_at      TIMESTAMP NOT NULL DEFAULT (now()),
    deleted_at      TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE login_users;
-- +goose StatementEnd
