package main

import (
	"log/slog"

	"google.golang.org/grpc"
	pb "minimall-protocol/gen/go/pb"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/user"
	"minimall-lab/migrations"
)

func main() {
	app, err := kit.Bootstrap(kit.AppOptions{
		ConfigPath:    "configs/user-service.yml",
		DSN:           func(c kit.MySQLConfig) string { return c.UserDSN },
		MigrationFS:   migrations.FS,
		MigrationPath: "user_db",
	})
	if err != nil {
		slog.Error("bootstrap", "error", err)
		return
	}
	defer app.Close()

	userMetrics := user.NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := user.NewService(user.NewMySQLRepository(app.DB), userMetrics)
	if err := app.Serve(func(s *grpc.Server) {
		pb.RegisterUserServiceServer(s, user.NewGRPCServer(svc))
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
