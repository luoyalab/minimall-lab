-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS product_ratings (
  rating_id VARCHAR(64) PRIMARY KEY,
  order_id VARCHAR(64) NOT NULL,
  product_id VARCHAR(64) NOT NULL,
  user_id VARCHAR(64) NOT NULL,
  stars TINYINT NOT NULL,
  content TEXT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE(order_id, product_id),
  INDEX idx_ratings_product_created (product_id, created_at),
  INDEX idx_ratings_user_created (user_id, created_at)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS product_ratings;
-- +goose StatementEnd
