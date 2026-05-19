package kit

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"time"
)

func StartOutboxPublisher(ctx context.Context, db *sql.DB, bus *EventBus, logger *slog.Logger, metrics *Metrics) {
	ticker := time.NewTicker(time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				publishOutboxBatch(ctx, db, bus, logger, metrics)
			}
		}
	}()
}

func publishOutboxBatch(ctx context.Context, db *sql.DB, bus *EventBus, logger *slog.Logger, metrics *Metrics) {
	rows, err := db.QueryContext(ctx, `SELECT id, subject, event_type, payload FROM outbox_events WHERE published = 0 ORDER BY id LIMIT 20`)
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
		var payload map[string]any
		if err := json.Unmarshal([]byte(payloadRaw), &payload); err != nil {
			logger.Warn("decode outbox payload failed", "id", id, "error", err)
			continue
		}
		if err := bus.Publish(subject, Event{ID: NewID("evt"), Type: eventType, Payload: payload}); err != nil {
			logger.Warn("publish outbox failed", "id", id, "error", err)
			continue
		}
		if _, err := db.ExecContext(ctx, `UPDATE outbox_events SET published = 1, published_at = NOW() WHERE id = ?`, id); err != nil {
			logger.Warn("mark outbox failed", "id", id, "error", err)
			continue
		}
		metrics.Inc("minimall_outbox_published_total")
	}
}
