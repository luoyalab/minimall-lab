package inventory

import (
	"context"

	pb "minimall-protocol/gen/go/pb"
)

type GRPCServer struct {
	pb.UnimplementedInventoryServiceServer
	svc *Service
}

func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) SetStock(ctx context.Context, req *pb.SetStockRequest) (*pb.StockResponse, error) {
	st, err := s.svc.SetStock(ctx, req.ProductId, int(req.Quantity))
	if err != nil {
		return nil, err
	}
	return &pb.StockResponse{ProductId: st.ProductID, Quantity: int32(st.Quantity)}, nil
}

func (s *GRPCServer) GetStock(ctx context.Context, req *pb.GetStockRequest) (*pb.StockResponse, error) {
	st, err := s.svc.GetStock(ctx, req.ProductId)
	if err != nil {
		return nil, err
	}
	return &pb.StockResponse{ProductId: st.ProductID, Quantity: int32(st.Quantity)}, nil
}

func (s *GRPCServer) DeductStock(ctx context.Context, req *pb.StockMutationRequest) (*pb.StockResponse, error) {
	st, err := s.svc.DeductStock(ctx, req.ProductId, int(req.Quantity))
	if err != nil {
		return nil, err
	}
	return &pb.StockResponse{ProductId: st.ProductID, Quantity: int32(st.Quantity)}, nil
}

func (s *GRPCServer) RollbackStock(ctx context.Context, req *pb.StockMutationRequest) (*pb.StockResponse, error) {
	if err := s.svc.RollbackStock(ctx, req.ProductId, int(req.Quantity)); err != nil {
		return nil, err
	}
	return &pb.StockResponse{ProductId: req.ProductId}, nil
}
