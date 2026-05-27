-- +goose Up
-- +goose StatementBegin
CREATE INDEX idx_order_read_user_created ON order_read_model (user_id, created_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_order_read_user_created ON order_read_model;
-- +goose StatementEnd
