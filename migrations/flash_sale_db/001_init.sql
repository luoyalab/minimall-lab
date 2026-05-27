-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS flash_activities (
  activity_id VARCHAR(64) PRIMARY KEY,
  title VARCHAR(255) NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'draft',
  start_at TIMESTAMP NOT NULL,
  end_at TIMESTAMP NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_flash_activities_status (status),
  INDEX idx_flash_activities_window (start_at, end_at)
);

CREATE TABLE IF NOT EXISTS flash_activity_skus (
  activity_id VARCHAR(64) NOT NULL,
  product_id VARCHAR(64) NOT NULL,
  flash_price_cents BIGINT NOT NULL,
  total_quota INT NOT NULL,
  sold_count INT NOT NULL DEFAULT 0,
  limit_per_user INT NOT NULL DEFAULT 1,
  PRIMARY KEY (activity_id, product_id),
  CONSTRAINT fk_flash_sku_activity FOREIGN KEY (activity_id) REFERENCES flash_activities(activity_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS flash_reservations (
  reservation_id VARCHAR(64) PRIMARY KEY,
  activity_id VARCHAR(64) NOT NULL,
  product_id VARCHAR(64) NOT NULL,
  user_id VARCHAR(64) NOT NULL,
  quantity INT NOT NULL,
  flash_price_cents BIGINT NOT NULL,
  status VARCHAR(32) NOT NULL DEFAULT 'reserved',
  idempotency_key VARCHAR(128) NOT NULL,
  expires_at TIMESTAMP NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uk_flash_idempotency (idempotency_key),
  INDEX idx_flash_res_user (user_id, activity_id),
  INDEX idx_flash_res_status_exp (status, expires_at)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS flash_reservations;
DROP TABLE IF EXISTS flash_activity_skus;
DROP TABLE IF EXISTS flash_activities;
-- +goose StatementEnd
