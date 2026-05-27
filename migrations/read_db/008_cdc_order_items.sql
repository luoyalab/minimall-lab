-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS order_item_read_model (
  order_id VARCHAR(64) NOT NULL,
  product_id VARCHAR(64) NOT NULL,
  quantity INT NOT NULL,
  price BIGINT NOT NULL,
  line_amount BIGINT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (order_id, product_id),
  INDEX idx_item_product (product_id, created_at),
  INDEX idx_item_created (created_at)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS order_item_read_model;
-- +goose StatementEnd
