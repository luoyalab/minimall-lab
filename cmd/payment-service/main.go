package main

import (
	"log/slog"

	"google.golang.org/grpc"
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

	if err := app.Serve(func(s *grpc.Server) {
		h := payment.NewHandler(payment.NewService(payment.NewMySQLRepository(app.DB), app.Bus))
		kit.RegisterMapService(s, kit.ServicePayment, map[string]kit.StructHandler{
			"CreatePayment": h.CreatePayment,
			"PayOrder":      h.PayOrder,
			"GetPayment":    h.GetPayment,
		})
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
