-- +goose Up
-- +goose StatementBegin
DROP TABLE IF EXISTS inventory;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS inventory (
  product_id VARCHAR(64) PRIMARY KEY,
  quantity INT NOT NULL DEFAULT 0
);
-- +goose StatementEnd
