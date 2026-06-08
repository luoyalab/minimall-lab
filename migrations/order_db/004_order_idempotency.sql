-- +goose Up
ALTER TABLE orders
  ADD COLUMN idempotency_key VARCHAR(128) NULL AFTER reservation_id,
  ADD UNIQUE KEY uk_orders_idempotency (idempotency_key);

-- +goose Down
ALTER TABLE orders
  DROP INDEX uk_orders_idempotency,
  DROP COLUMN idempotency_key;
