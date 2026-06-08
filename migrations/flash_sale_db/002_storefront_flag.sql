-- +goose Up
-- +goose StatementBegin
ALTER TABLE flash_activities
  ADD COLUMN is_storefront TINYINT(1) NOT NULL DEFAULT 0,
  ADD INDEX idx_flash_storefront (is_storefront, status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE flash_activities
  DROP INDEX idx_flash_storefront,
  DROP COLUMN is_storefront;
-- +goose StatementEnd
