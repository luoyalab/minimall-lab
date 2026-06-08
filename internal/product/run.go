package product

import (
	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Run wires dependencies and starts product-service.
func Run(app *kit.App) error {
	repo := NewMySQLRepository(app.DB)
	if app.Redis != nil {
		repo = NewCachedRepository(repo, app.Redis)
	}
	metrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := NewService(repo, app.Assets, metrics)

	_ = func(s *grpc.Server) {
		pb.RegisterProductServiceServer(s, NewGRPCServer(svc))
	}
	return app.Serve(func(s *grpc.Server) {
		pb.RegisterProductServiceServer(s, NewGRPCServer(svc))
	})
}
