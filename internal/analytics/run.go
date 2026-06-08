package analytics

import (
	"fmt"

	"google.golang.org/grpc"
	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Run wires dependencies and starts analytics-service.
func Run(app *kit.App) error {
	sub, err := events.Subscriber(app.NATS, app.Config.NATS)
	if err != nil {
		return err
	}

	metrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := NewService(NewMySQLRepository(app.DB), sub, metrics, app.Logger)
	if err := svc.Start(); err != nil {
		return fmt.Errorf("analytics consumer: %w", err)
	}

	return app.Serve(func(s *grpc.Server) {
		pb.RegisterAnalyticsServiceServer(s, NewGRPCServer(svc))
	})
}
