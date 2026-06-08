package notification

import (
	"fmt"

	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
)

// Run wires dependencies and starts notification-service (health/metrics HTTP only).
func Run(app *kit.App) error {
	sub, err := events.Subscriber(app.NATS, app.Config.NATS)
	if err != nil {
		return err
	}

	metrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	if err := NewService(sub, metrics, app.Logger).Start(); err != nil {
		return fmt.Errorf("subscribe nats: %w", err)
	}
	return app.Serve(nil)
}
