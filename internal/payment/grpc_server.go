package payment

import (
	"context"

	pb "minimall-protocol/gen/go/pb"
)

type GRPCServer struct {
	pb.UnimplementedPaymentServiceServer
	svc *Service
}

func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) CreatePayment(ctx context.Context, req *pb.CreatePaymentRequest) (*pb.Payment, error) {
	p, err := s.svc.CreatePayment(ctx, req.OrderId, req.Amount, req.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	return paymentToPB(p), nil
}

func (s *GRPCServer) PayOrder(ctx context.Context, req *pb.PayOrderRequest) (*pb.Payment, error) {
	p, err := s.svc.PayOrder(ctx, req.OrderId)
	if err != nil {
		return nil, err
	}
	return paymentToPB(p), nil
}

func (s *GRPCServer) GetPayment(ctx context.Context, req *pb.GetPaymentRequest) (*pb.Payment, error) {
	p, err := s.svc.GetPayment(ctx, req.PaymentId)
	if err != nil {
		return nil, err
	}
	return paymentToPB(p), nil
}

func paymentToPB(p Payment) *pb.Payment {
	return &pb.Payment{
		PaymentId:      p.PaymentID,
		OrderId:        p.OrderID,
		Amount:         p.Amount,
		Status:         p.Status,
		IdempotencyKey: p.IdempotencyKey,
	}
}
