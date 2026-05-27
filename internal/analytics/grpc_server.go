package analytics

import (
	"context"

	"minimall-lab/internal/kit/errors"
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

func (s *GRPCServer) ListOrders(ctx context.Context, req *pb.OrderQuery) (*pb.ListOrdersResponse, error) {
	resp, err := s.svc.ListOrders(ctx, req)
	if err != nil {
		return nil, mapQueryError(err)
	}
	return resp, nil
}

func (s *GRPCServer) DailyStats(ctx context.Context, req *pb.DailyStatsQuery) (*pb.DailyStatsResponse, error) {
	resp, err := s.svc.DailyStats(ctx, req)
	if err != nil {
		return nil, mapQueryError(err)
	}
	return resp, nil
}

func (s *GRPCServer) ProductSales(ctx context.Context, req *pb.ProductSalesQuery) (*pb.ProductSalesResponse, error) {
	return s.svc.ProductSales(ctx, req)
}

func (s *GRPCServer) CDCStatus(ctx context.Context, _ *pb.Empty) (*pb.CDCStatusResponse, error) {
	return s.svc.CDCStatus(ctx)
}

func mapQueryError(err error) error {
	if err == nil {
		return nil
	}
	return errors.ErrBadRequestErr.Wrap(err.Error())
}
