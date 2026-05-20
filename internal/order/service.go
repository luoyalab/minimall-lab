package order

import (
	"context"
	"log/slog"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

const (
	StatusStockLocked    = "STOCK_LOCKED"
	StatusPaymentPending = "PAYMENT_PENDING"
)

// UserClient is the interface for the user service.
type UserClient interface {
	GetUser(ctx context.Context, userID string) error
}

// ProductClient is the interface for the product service.
type ProductClient interface {
	GetProduct(ctx context.Context, productID string) (map[string]any, error)
}

// InventoryClient is the interface for the inventory service.
type InventoryClient interface {
	DeductStock(ctx context.Context, productID string, quantity int) error
	RollbackStock(ctx context.Context, productID string, quantity int) error
}

// PaymentClient is the interface for the payment service.
type PaymentClient interface {
	CreatePayment(ctx context.Context, orderID string, amount int64) (map[string]any, error)
}

type Service struct {
	repo        Repository
	userCli     UserClient
	productCli  ProductClient
	inventoryCli InventoryClient
	paymentCli  PaymentClient
	publisher   kit.EventPublisher
}

func NewService(repo Repository, userCli UserClient, productCli ProductClient, inventoryCli InventoryClient, paymentCli PaymentClient, publisher kit.EventPublisher) *Service {
	return &Service{
		repo:        repo,
		userCli:     userCli,
		productCli:  productCli,
		inventoryCli: inventoryCli,
		paymentCli:  paymentCli,
		publisher:   publisher,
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
	OrderID string
	UserID  string
	Amount  int64
	Status  string
	Items   []kit.OrderItem
	Payment map[string]any
}

func (s *Service) CreateOrder(ctx context.Context, req CreateOrderReq) (*CreateOrderResp, error) {
	if err := s.userCli.GetUser(ctx, req.UserID); err != nil {
		return nil, errors.ErrUserNotFound.Wrap("user not found", "userID", req.UserID)
	}

	orderID := kit.NewID("ord")
	var amount int64
	var items []kit.OrderItem
	var deducted []OrderItemInput

	for _, raw := range req.Items {
		product, err := s.productCli.GetProduct(ctx, raw.ProductID)
		if err != nil {
			s.rollback(ctx, deducted)
			return nil, errors.ErrProductNotFound.Wrap("product not found", "productID", raw.ProductID)
		}
		if err := s.inventoryCli.DeductStock(ctx, raw.ProductID, raw.Quantity); err != nil {
			s.rollback(ctx, deducted)
			return nil, errors.ErrInsufficientStock.Wrap("insufficient stock", "productID", raw.ProductID, "quantity", raw.Quantity)
		}
		price := kit.Int64(product["price"])
		amount += price * int64(raw.Quantity)
		items = append(items, kit.OrderItem{ProductID: raw.ProductID, Quantity: raw.Quantity, Price: price})
		deducted = append(deducted, raw)
	}

	order := kit.Order{OrderID: orderID, UserID: req.UserID, Amount: amount, Status: StatusStockLocked}
	event := kit.Event{
		ID:    kit.NewID("evt"),
		Topic: "order.events",
		Type:  "OrderCreated",
		Payload: map[string]any{
			"orderID": orderID, "userID": req.UserID, "amount": amount, "status": StatusStockLocked,
		},
	}
	if err := s.repo.CreateOrder(ctx, order, items, event); err != nil {
		s.rollback(ctx, deducted)
		return nil, err
	}

	payment, err := s.paymentCli.CreatePayment(ctx, orderID, amount)
	if err != nil {
		return nil, err
	}

	_ = s.repo.UpdateStatus(ctx, orderID, StatusPaymentPending)

	slog.Default().LogAttrs(ctx, slog.LevelInfo, "order created",
		slog.String("orderID", orderID), slog.String("userID", req.UserID), slog.Int64("amount", amount))

	return &CreateOrderResp{
		OrderID: orderID, UserID: req.UserID, Amount: amount,
		Status: StatusPaymentPending, Items: items, Payment: payment,
	}, nil
}

func (s *Service) GetOrder(ctx context.Context, orderID string) (kit.Order, []kit.OrderItem, error) {
	order, items, err := s.repo.GetOrder(ctx, orderID)
	if err != nil {
		return kit.Order{}, nil, errors.ErrOrderNotFound.Wrap("order not found", "orderID", orderID)
	}
	return order, items, nil
}

func (s *Service) rollback(ctx context.Context, items []OrderItemInput) {
	for _, item := range items {
		if err := s.inventoryCli.RollbackStock(ctx, item.ProductID, item.Quantity); err != nil {
			slog.Default().Error("rollback failed", "error", err, "productID", item.ProductID)
		}
	}
}
