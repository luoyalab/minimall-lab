-- +goose Up
ALTER TABLE payments
  ADD COLUMN idempotency_key VARCHAR(128) NULL AFTER status,
  ADD UNIQUE KEY uk_payments_idempotency (idempotency_key);

-- +goose Down
ALTER TABLE payments
  DROP INDEX uk_payments_idempotency,
  DROP COLUMN idempotency_key;
