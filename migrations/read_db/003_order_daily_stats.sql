-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS order_daily_stats (
  stat_date DATE PRIMARY KEY,
  order_count BIGINT NOT NULL DEFAULT 0,
  paid_count BIGINT NOT NULL DEFAULT 0,
  revenue BIGINT NOT NULL DEFAULT 0,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS order_daily_stats;
-- +goose StatementEnd
