package flashsale

import (
	"time"

	"google.golang.org/grpc"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Run wires dependencies and starts flash-sale-service.
func Run(app *kit.App) error {
	repo := NewMySQLRepository(app.DB)
	cache := NewStockCache(app.Redis)
	metrics := NewMetrics(app.Metrics.Registerer(), app.Config.Service.Name)
	svc := NewService(repo, cache, metrics)
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-app.Context().Done():
				return
			case <-ticker.C:
				svc.reconcileExpiredReservations(app.Context(), time.Now().UTC())
			}
		}
	}()
	return app.Serve(func(s *grpc.Server) {
		pb.RegisterFlashSaleServiceServer(s, NewGRPCServer(svc))
	})
}
