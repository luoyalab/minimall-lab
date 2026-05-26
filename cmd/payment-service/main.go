package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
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

	svc := payment.NewService(payment.NewMySQLRepository(app.DB))
	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterPaymentServiceServer(s, payment.NewGRPCServer(svc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
