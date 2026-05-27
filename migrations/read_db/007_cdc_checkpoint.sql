-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS cdc_checkpoint (
  stream_name VARCHAR(64) PRIMARY KEY,
  binlog_file VARCHAR(255) NOT NULL,
  binlog_pos BIGINT UNSIGNED NOT NULL,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS cdc_checkpoint;
-- +goose StatementEnd
