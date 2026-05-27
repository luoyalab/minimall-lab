package order

import (
	"context"
	"log/slog"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

type UserPort interface {
	GetUser(ctx context.Context, userID string) error
}

type ProductPort interface {
	GetProduct(ctx context.Context, productID string) (*pb.Product, error)
}

type InventoryPort interface {
	DeductStock(ctx context.Context, productID string, quantity int32) error
	RollbackStock(ctx context.Context, productID string, quantity int32) error
}

type PaymentPort interface {
	CreatePayment(ctx context.Context, orderID string, amount int64) (*pb.Payment, error)
}

type Service struct {
	repo      Repository
	users     UserPort
	products  ProductPort
	inventory InventoryPort
	payments  PaymentPort
	metrics   *Metrics
	logger    *slog.Logger
}

func NewService(repo Repository, users UserPort, products ProductPort, inventory InventoryPort, payments PaymentPort, metrics *Metrics) *Service {
	return &Service{
		repo:      repo,
		users:     users,
		products:  products,
		inventory: inventory,
		payments:  payments,
		metrics:   metrics,
		logger:    slog.Default(),
	}
}

type CreateOrderReq struct {
	UserID string
	Items  []OrderItemInput
}

type OrderItemInput struct {
	ProductID string
	Quantity  int
}

type CreateOrderResp struct {
	Order   Order
	Items   []OrderItem
	Payment *pb.Payment
}

func (s *Service) CreateOrder(ctx context.Context, req CreateOrderReq) (*CreateOrderResp, error) {
	if err := s.users.GetUser(ctx, req.UserID); err != nil {
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, errors.ErrUserNotFound.Wrap("user not found", "userID", req.UserID)
	}

	orderID := kit.NewID("ord")
	var amount int64
	var items []OrderItem
	var deducted []OrderItemInput

	for _, raw := range req.Items {
		product, err := s.products.GetProduct(ctx, raw.ProductID)
		if err != nil {
			s.rollback(ctx, deducted)
			s.metrics.RecordOrder(kit.MetricResultFailure, 0)
			return nil, errors.ErrProductNotFound.Wrap("product not found", "productID", raw.ProductID)
		}
		if err := s.inventory.DeductStock(ctx, raw.ProductID, int32(raw.Quantity)); err != nil {
			s.rollback(ctx, deducted)
			s.metrics.RecordOrder(kit.MetricResultFailure, 0)
			return nil, errors.ErrInsufficientStock.Wrap("insufficient stock", "productID", raw.ProductID, "quantity", raw.Quantity)
		}
		price := product.Price
		amount += price * int64(raw.Quantity)
		items = append(items, OrderItem{ProductID: raw.ProductID, Quantity: raw.Quantity, Price: price})
		deducted = append(deducted, raw)
	}

	order := Order{OrderID: orderID, UserID: req.UserID, Amount: amount, Status: StatusStockLocked}
	outbox, err := outboxOrderCreated(order)
	if err != nil {
		s.rollback(ctx, deducted)
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, err
	}
	if err := s.repo.CreateOrder(ctx, order, items, outbox); err != nil {
		s.rollback(ctx, deducted)
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, err
	}

	payment, err := s.payments.CreatePayment(ctx, orderID, amount)
	if err != nil {
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, err
	}

	_ = s.repo.UpdateStatus(ctx, orderID, StatusPaymentPending)
	order.Status = StatusPaymentPending

	s.metrics.RecordOrder(kit.MetricResultSuccess, amount)
	s.logger.LogAttrs(ctx, slog.LevelInfo, "order created",
		slog.String("orderID", orderID), slog.String("userID", req.UserID), slog.Int64("amount", amount))

	return &CreateOrderResp{Order: order, Items: items, Payment: payment}, nil
}

func (s *Service) GetOrder(ctx context.Context, orderID string) (Order, []OrderItem, error) {
	order, items, err := s.repo.GetOrder(ctx, orderID)
	if err != nil {
		return Order{}, nil, errors.ErrOrderNotFound.Wrap("order not found", "orderID", orderID)
	}
	return order, items, nil
}

func (s *Service) rollback(ctx context.Context, deducted []OrderItemInput) {
	for _, item := range deducted {
		_ = s.inventory.RollbackStock(ctx, item.ProductID, int32(item.Quantity))
	}
}
