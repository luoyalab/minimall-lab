package main

import (
	"log/slog"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/product"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/product-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.ProductDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "product_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	if err := app.Serve(func(s *grpc.Server) {
		h := product.NewHandler(product.NewService(product.NewMySQLRepository(app.DB)))
		kit.RegisterMapService(s, kit.ServiceProduct, map[string]kit.StructHandler{
			"CreateProduct": h.CreateProduct,
			"GetProduct":    h.GetProduct,
			"ListProducts":  h.ListProducts,
		})
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
