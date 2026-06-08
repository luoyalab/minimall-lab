package rating

import (
	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Run wires dependencies and starts rating-service.
func Run(app *kit.App) error {
	metrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := NewService(NewMySQLRepository(app.DB), metrics)
	return app.Serve(func(s *grpc.Server) {
		pb.RegisterRatingServiceServer(s, NewGRPCServer(svc))
	})
}
