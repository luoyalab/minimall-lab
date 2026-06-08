package payment

import (
	"google.golang.org/grpc"
	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Run wires dependencies and starts payment-service.
func Run(app *kit.App) error {
	metrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	if err := events.StartOutboxIfEnabled(app, metrics.RecordOutboxPublished); err != nil {
		return err
	}
	svc := NewService(NewMySQLRepository(app.DB), metrics)
	return app.Serve(func(s *grpc.Server) {
		pb.RegisterPaymentServiceServer(s, NewGRPCServer(svc))
	})
}
