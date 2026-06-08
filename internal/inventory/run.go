package inventory

import (
	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Run wires dependencies and starts inventory-service.
func Run(app *kit.App) error {
	repo := NewMySQLRepository(app.DB)
	if app.Redis != nil {
		repo = NewRedisLockRepository(repo, app.Redis)
	}
	metrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := NewService(repo, metrics)
	return app.Serve(func(s *grpc.Server) {
		pb.RegisterInventoryServiceServer(s, NewGRPCServer(svc))
	})
}
