package gateway

import (
	"fmt"
	"time"

	"minimall-lab/internal/kit"
)

// Run wires dependencies and starts api-gateway.
func Run(app *kit.App) error {
	if err := app.Register(); err != nil {
		return fmt.Errorf("register gateway: %w", err)
	}

	settings := NewRuntimeSettings(app.Config.Gateway)
	WatchGatewayConfig(app.Context(), app.Discovery, app.Config.Gateway.EtcdConfigKey, settings)

	clients, err := dialClients(app)
	if err != nil {
		return err
	}

	gwMetrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	router := SetupRouter(RouterOptions{
		Clients:        clients,
		Platform:       app.Metrics,
		GatewayMetrics: gwMetrics,
		Settings:       settings,
		Redis:          app.Redis,
		Ready:          app.ReadinessStatus,
		ServiceName:    app.Config.Service.Name,
		TracingEnabled: app.Config.Observability.TracingEnabled,
	})
	return app.ListenHTTP(router)
}

func dialClients(app *kit.App) (*Clients, error) {
	const attempts = 30
	var lastErr error
	for i := 1; i <= attempts; i++ {
		clients, err := NewClients(app.Context(), app.RPC)
		if err == nil {
			if i > 1 {
				app.Logger.Info("grpc clients ready", "attempt", i)
			}
			return clients, nil
		}
		lastErr = err
		app.Logger.Warn("grpc clients not ready", "attempt", i, "error", err)
		select {
		case <-app.Context().Done():
			return nil, app.Context().Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, fmt.Errorf("grpc clients: %w", lastErr)
}
