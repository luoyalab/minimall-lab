-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS addresses (
  address_id VARCHAR(64) PRIMARY KEY,
  user_id VARCHAR(64) NOT NULL,
  contact_name VARCHAR(128) NOT NULL,
  phone VARCHAR(32) NOT NULL,
  region VARCHAR(256) NOT NULL,
  detail VARCHAR(512) NOT NULL,
  is_default TINYINT NOT NULL DEFAULT 0,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_addresses_user (user_id, is_default)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS addresses;
-- +goose StatementEnd
