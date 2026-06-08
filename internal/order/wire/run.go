package wire

import (
	"fmt"

	"google.golang.org/grpc"
	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/order"
	"minimall-lab/internal/order/client"
	pb "minimall-protocol/gen/go/pb"
)

// Run wires dependencies and starts order-service (gRPC + event consumer).
func Run(app *kit.App) error {
	metrics := order.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)

	pub, sub, err := events.Messaging(app.NATS, app.Config.NATS)
	if err != nil {
		return fmt.Errorf("order messaging: %w", err)
	}
	if app.Config.Outbox.Enabled && app.DB != nil && app.NATS != nil {
		kit.StartOutboxPublisher(app.Context(), app.DB, pub, app.Logger, app.Metrics, metrics.RecordOutboxPublished)
	}

	ports, err := client.NewPorts(app.RPC)
	if err != nil {
		return err
	}

	svc := order.NewService(
		order.NewMySQLRepository(app.DB),
		ports.User,
		ports.Product,
		ports.Inventory,
		ports.Payment,
		ports.FlashSale,
		ports.Cart,
		metrics,
	)
	if err := order.NewConsumer(sub, svc, app.Logger).Start(); err != nil {
		return fmt.Errorf("order event consumer: %w", err)
	}
	go order.StartPaymentTimeoutCompensator(app.Context(), svc, app.Logger)

	return app.Serve(func(s *grpc.Server) {
		pb.RegisterOrderServiceServer(s, order.NewGRPCServer(svc))
	})
}
