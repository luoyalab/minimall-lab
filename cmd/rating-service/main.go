package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/rating"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/rating-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.ReadDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "read_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	repo := rating.NewMySQLRepository(app.DB)
	metrics := rating.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := rating.NewService(repo, metrics)

	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterRatingServiceServer(s, rating.NewGRPCServer(svc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}

