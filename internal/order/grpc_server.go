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
	in := CreateOrderReq{UserID: req.UserId, ReservationID: req.ReservationId, IdempotencyKey: req.IdempotencyKey}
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

func (s *GRPCServer) ListUserOrders(ctx context.Context, req *pb.ListUserOrdersRequest) (*pb.ListUserOrdersResponse, error) {
	orders, total, err := s.svc.ListUserOrders(ctx, req.UserId, req.Status, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, err
	}
	page := int(req.Page)
	if page < 1 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	out := &pb.ListUserOrdersResponse{Total: total, Page: int32(page), PageSize: int32(pageSize)}
	for _, o := range orders {
		out.Orders = append(out.Orders, orderToPB(o, nil, nil))
	}
	return out, nil
}

func orderToPB(order Order, items []OrderItem, payment *pb.Payment) *pb.Order {
	out := &pb.Order{
		OrderId:        order.OrderID,
		UserId:         order.UserID,
		Amount:         order.Amount,
		Status:         order.Status,
		ReservationId:  order.ReservationID,
		IdempotencyKey: order.IdempotencyKey,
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
