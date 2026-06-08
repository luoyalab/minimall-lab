package kit

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

func StartOutboxPublisher(ctx context.Context, db *sql.DB, pub EventPublisher, logger *slog.Logger, metrics *Metrics, onPublished func()) {
	ticker := time.NewTicker(time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				publishOutboxBatch(ctx, db, pub, logger, metrics, onPublished)
			}
		}
	}()
}

func publishOutboxBatch(ctx context.Context, db *sql.DB, pub EventPublisher, logger *slog.Logger, metrics *Metrics, onPublished func()) {
	queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	owner := NewID("outbox")
	claimed, err := claimOutboxBatch(queryCtx, db, owner, 20)
	if err != nil {
		logger.Warn("claim outbox failed", "error", err)
		return
	}
	if claimed == 0 {
		return
	}

	rows, err := db.QueryContext(queryCtx, `
		SELECT id, subject, event_type, payload
		FROM outbox_events
		WHERE published = 0 AND publishing = 1 AND status = 'publishing' AND locked_by = ?
		ORDER BY id
	`, owner)
	if err != nil {
		logger.Warn("query outbox failed", "error", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var subject, eventType, payloadRaw string
		if err := rows.Scan(&id, &subject, &eventType, &payloadRaw); err != nil {
			logger.Warn("scan outbox failed", "error", err)
			continue
		}
		if err := pub.Publish(subject, BusMessage{
			ID:      NewID("evt"),
			Type:    eventType,
			Payload: []byte(payloadRaw),
		}); err != nil {
			logger.Warn("publish outbox failed", "id", id, "error", err)
			releaseOutbox(ctx, db, id, err)
			continue
		}
		markCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err = db.ExecContext(markCtx, `
			UPDATE outbox_events
			SET status = 'published', published = 1, publishing = 0, locked_by = NULL, locked_until = NULL, published_at = NOW(), last_error = NULL, failed_reason = NULL
			WHERE id = ? AND locked_by = ?
		`, id, owner)
		cancel()
		if err != nil {
			logger.Warn("mark outbox failed", "id", id, "error", err)
			releaseOutbox(ctx, db, id, err)
			continue
		}
		if onPublished != nil {
			onPublished()
		}
	}
	if err := rows.Err(); err != nil {
		logger.Warn("iterate outbox failed", "error", err)
	}
}

func claimOutboxBatch(ctx context.Context, db *sql.DB, owner string, limit int) (int64, error) {
	result, err := db.ExecContext(ctx, fmt.Sprintf(`
		UPDATE outbox_events
		SET status = 'publishing', publishing = 1, locked_by = ?, locked_until = DATE_ADD(NOW(), INTERVAL 30 SECOND), attempts = attempts + 1, retry_count = retry_count + 1
		WHERE published = 0 AND status IN ('pending', 'failed') AND (publishing = 0 OR locked_until < NOW())
		ORDER BY id
		LIMIT %d
	`, limit), owner)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func releaseOutbox(ctx context.Context, db *sql.DB, id int64, cause error) {
	releaseCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, _ = db.ExecContext(releaseCtx, `
		UPDATE outbox_events
		SET status = 'failed', publishing = 0, locked_by = NULL, locked_until = NULL, last_error = ?, failed_reason = ?
		WHERE id = ?
	`, cause.Error(), cause.Error(), id)
}
