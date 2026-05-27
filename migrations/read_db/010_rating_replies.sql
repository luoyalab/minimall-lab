-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS rating_replies (
  reply_id VARCHAR(64) PRIMARY KEY,
  rating_id VARCHAR(64) NOT NULL,
  user_id VARCHAR(64) NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE(rating_id, user_id),
  INDEX idx_replies_rating_created (rating_id, created_at),
  INDEX idx_replies_user_created (user_id, created_at)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rating_replies;
-- +goose StatementEnd
