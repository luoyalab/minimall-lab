-- +goose Up
-- +goose StatementBegin
ALTER TABLE users
  ADD COLUMN username VARCHAR(64) NULL UNIQUE AFTER user_id,
  ADD COLUMN password_hash VARCHAR(255) NULL AFTER nickname;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users
  DROP COLUMN username,
  DROP COLUMN password_hash;
-- +goose StatementEnd
