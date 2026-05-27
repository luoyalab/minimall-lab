-- +goose Up
-- +goose StatementBegin
ALTER TABLE orders
  ADD COLUMN reservation_id VARCHAR(64) NULL AFTER status;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE orders
  DROP COLUMN reservation_id;
-- +goose StatementEnd
