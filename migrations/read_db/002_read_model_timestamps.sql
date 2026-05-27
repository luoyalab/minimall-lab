-- +goose Up
-- +goose StatementBegin
ALTER TABLE order_read_model
  ADD COLUMN created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  ADD COLUMN paid_at TIMESTAMP NULL DEFAULT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE order_read_model
  DROP COLUMN paid_at,
  DROP COLUMN created_at;
-- +goose StatementEnd
