package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/payment"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/payment-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.PaymentDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "payment_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	paymentMetrics := payment.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)

	if app.Config.Outbox.Enabled && app.DB != nil && app.NATS != nil {
		pub, _, err := events.Messaging(app.NATS, app.Config.NATS)
		if err != nil {
			slog.Error("payment event publisher", "error", err)
			return
		}
		kit.StartOutboxPublisher(app.Context(), app.DB, pub, app.Logger, app.Metrics, paymentMetrics.RecordOutboxPublished)
	}

	svc := payment.NewService(payment.NewMySQLRepository(app.DB), paymentMetrics)
	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterPaymentServiceServer(s, payment.NewGRPCServer(svc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
