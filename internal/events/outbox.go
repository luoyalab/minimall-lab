package events

import (
	"fmt"

	"minimall-lab/internal/kit"
)

// StartOutboxIfEnabled wires the transactional outbox publisher when configured.
func StartOutboxIfEnabled(app *kit.App, onPublished func()) error {
	if !app.Config.Outbox.Enabled || app.DB == nil || app.NATS == nil {
		return nil
	}
	pub, _, err := Messaging(app.NATS, app.Config.NATS)
	if err != nil {
		return fmt.Errorf("outbox messaging: %w", err)
	}
	kit.StartOutboxPublisher(app.Context(), app.DB, pub, app.Logger, app.Metrics, onPublished)
	return nil
}
