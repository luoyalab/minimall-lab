package main

import (
	"log/slog"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/payment"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath: "configs/payment-service.yml",
		DSN:        func(c kit.MySQLConfig) string { return c.PaymentDSN },
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	if err := app.Serve(func(s *grpc.Server) {
		h := payment.NewHandler(payment.NewService(payment.NewMySQLRepository(app.DB), app.Bus))
		kit.RegisterStructService(s, "payment-service", map[string]kit.StructHandler{
			"CreatePayment": h.CreatePayment,
			"PayOrder":      h.PayOrder,
			"GetPayment":    h.GetPayment,
		})
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
