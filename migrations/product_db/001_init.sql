-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS products (
  product_id VARCHAR(64) PRIMARY KEY,
  name VARCHAR(128) NOT NULL,
  price BIGINT NOT NULL,
  image_object_key VARCHAR(255) NOT NULL DEFAULT ''
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS products;
-- +goose StatementEnd
