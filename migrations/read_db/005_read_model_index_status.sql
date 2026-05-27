-- +goose Up
-- +goose StatementBegin
CREATE INDEX idx_order_read_status_created ON order_read_model (status, created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_order_read_status_created ON order_read_model;
-- +goose StatementEnd
