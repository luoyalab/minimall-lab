package order

import (
	"context"

	pb "minimall-protocol/gen/go/pb"
)

type GRPCServer struct {
	pb.UnimplementedOrderServiceServer
	svc *Service
}

func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

func (s *GRPCServer) CreateOrder(ctx context.Context, req *pb.CreateOrderRequest) (*pb.Order, error) {
	in := CreateOrderReq{UserID: req.UserId, ReservationID: req.ReservationId}
	for _, item := range req.Items {
		in.Items = append(in.Items, OrderItemInput{
			ProductID: item.ProductId,
			Quantity:  int(item.Quantity),
		})
	}
	resp, err := s.svc.CreateOrder(ctx, in)
	if err != nil {
		return nil, err
	}
	return orderToPB(resp.Order, resp.Items, resp.Payment), nil
}

func (s *GRPCServer) GetOrder(ctx context.Context, req *pb.GetOrderRequest) (*pb.Order, error) {
	order, items, err := s.svc.GetOrder(ctx, req.OrderId)
	if err != nil {
		return nil, err
	}
	return orderToPB(order, items, nil), nil
}

func orderToPB(order Order, items []OrderItem, payment *pb.Payment) *pb.Order {
	out := &pb.Order{
		OrderId:       order.OrderID,
		UserId:        order.UserID,
		Amount:        order.Amount,
		Status:        order.Status,
		ReservationId: order.ReservationID,
	}
	for _, item := range items {
		out.Items = append(out.Items, &pb.OrderItem{
			ProductId: item.ProductID,
			Quantity:  int32(item.Quantity),
			Price:     item.Price,
		})
	}
	if payment != nil {
		out.Payment = &pb.OrderPayment{
			PaymentId: payment.PaymentId,
			OrderId:   payment.OrderId,
			Amount:    payment.Amount,
			Status:    payment.Status,
		}
	}
	return out
}
