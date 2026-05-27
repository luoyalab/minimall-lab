-- +goose Up
-- +goose StatementBegin
ALTER TABLE rating_replies
  ADD COLUMN parent_reply_id VARCHAR(64) NULL AFTER rating_id,
  DROP INDEX rating_id,
  ADD INDEX idx_replies_rating_parent (rating_id, parent_reply_id),
  ADD INDEX idx_replies_parent (parent_reply_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE rating_replies
  DROP INDEX idx_replies_parent,
  DROP INDEX idx_replies_rating_parent,
  DROP COLUMN parent_reply_id,
  ADD UNIQUE KEY rating_id (rating_id, user_id);
-- +goose StatementEnd
