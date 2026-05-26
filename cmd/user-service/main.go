package main

import (
	"log/slog"

	"google.golang.org/grpc"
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

	if err := app.Serve(func(s *grpc.Server) {
		h := user.NewHandler(user.NewService(user.NewMySQLRepository(app.DB)))
		kit.RegisterMapService(s, kit.ServiceUser, map[string]kit.StructHandler{
			"CreateUser": h.CreateUser,
			"GetUser":    h.GetUser,
		})
	}); err != nil {
		slog.Error("serve", "error", err)
	}
}
