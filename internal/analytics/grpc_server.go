package analytics

import (
	"context"

	pb "minimall-protocol/gen/go/pb"
)

type GRPCServer struct {
	pb.UnimplementedAnalyticsServiceServer
	svc *Service
}

func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) Overview(ctx context.Context, _ *pb.Empty) (*pb.OverviewResponse, error) {
	total, paid, revenue, err := s.svc.Overview(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.OverviewResponse{TotalOrders: total, PaidOrders: paid, Revenue: revenue}, nil
}
