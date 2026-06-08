-- +goose Up
ALTER TABLE outbox_events
  ADD COLUMN status VARCHAR(32) NOT NULL DEFAULT 'pending' AFTER payload,
  ADD COLUMN retry_count INT NOT NULL DEFAULT 0 AFTER attempts,
  ADD COLUMN failed_reason TEXT NULL AFTER last_error,
  ADD INDEX idx_outbox_status (status, id);

UPDATE outbox_events
SET status = CASE
  WHEN published = 1 THEN 'published'
  WHEN publishing = 1 THEN 'publishing'
  WHEN last_error IS NOT NULL THEN 'failed'
  ELSE 'pending'
END;

-- +goose Down
ALTER TABLE outbox_events
  DROP INDEX idx_outbox_status,
  DROP COLUMN failed_reason,
  DROP COLUMN retry_count,
  DROP COLUMN status;
