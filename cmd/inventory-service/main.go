package main

import (
	"log/slog"

	"google.golang.org/grpc"
	"minimall-lab/internal/inventory"
	"minimall-lab/internal/kit"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath: "configs/inventory-service.yml",
		DSN:        func(c kit.MySQLConfig) string { return c.InventoryDSN },
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	if err := app.Serve(func(s *grpc.Server) {
		h := inventory.NewHandler(inventory.NewService(inventory.NewMySQLRepository(app.DB)))
		kit.RegisterStructService(s, "inventory-service", map[string]kit.StructHandler{
			"SetStock":      h.SetStock,
			"GetStock":      h.GetStock,
			"DeductStock":   h.DeductStock,
			"RollbackStock": h.RollbackStock,
		})
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
