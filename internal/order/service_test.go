package order

import (
	"context"
	"errors"
	"testing"

	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

type mockRepo struct {
	createErr error
	getOrder  Order
	getItems  []OrderItem
	getErr    error
}

func (m *mockRepo) CreateOrder(ctx context.Context, order Order, items []OrderItem, outbox kit.OutboxMessage) error {
	return m.createErr
}
func (m *mockRepo) GetOrder(ctx context.Context, orderID string) (Order, []OrderItem, error) {
	return m.getOrder, m.getItems, m.getErr
}
func (m *mockRepo) UpdateStatus(ctx context.Context, orderID, status string) error { return nil }

type mockUserClient struct{ err error }

func (m *mockUserClient) GetUser(ctx context.Context, userID string) error { return m.err }

type mockProductClient struct {
	product *pb.Product
	err     error
}

func (m *mockProductClient) GetProduct(ctx context.Context, productID string) (*pb.Product, error) {
	return m.product, m.err
}

type countingInventoryClient struct {
	failOnProduct string
	deductCalls   []string
	rollbackCalls int
}

func (m *countingInventoryClient) DeductStock(ctx context.Context, productID string, quantity int32) error {
	m.deductCalls = append(m.deductCalls, productID)
	if productID == m.failOnProduct {
		return errors.New("no stock")
	}
	return nil
}
func (m *countingInventoryClient) RollbackStock(ctx context.Context, productID string, quantity int32) error {
	m.rollbackCalls++
	return nil
}

type mockPaymentClient struct {
	payment *pb.Payment
	err     error
}

func (m *mockPaymentClient) CreatePayment(ctx context.Context, orderID string, amount int64) (*pb.Payment, error) {
	return m.payment, m.err
}

func TestCreateOrder_UserNotFound(t *testing.T) {
	svc := NewService(
		&mockRepo{},
		&mockUserClient{err: errors.New("not found")},
		&mockProductClient{},
		&countingInventoryClient{},
		&mockPaymentClient{},
		nil,
	)
	_, err := svc.CreateOrder(context.Background(), CreateOrderReq{
		UserID: "u1", Items: []OrderItemInput{{ProductID: "p1", Quantity: 1}},
	})
	if err == nil {
		t.Fatal("expected error for unknown user")
	}
}

func TestCreateOrder_Success(t *testing.T) {
	inv := &countingInventoryClient{}
	pay := mockPaymentClient{payment: &pb.Payment{PaymentId: "pay-1", Status: "PENDING"}}
	svc := NewService(
		&mockRepo{},
		&mockUserClient{},
		&mockProductClient{product: &pb.Product{Price: 100}},
		inv,
		&pay,
		nil,
	)
	resp, err := svc.CreateOrder(context.Background(), CreateOrderReq{
		UserID: "u1", Items: []OrderItemInput{{ProductID: "p1", Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Order.Amount != 200 {
		t.Fatalf("expected amount 200, got %d", resp.Order.Amount)
	}
	if resp.Order.Status != StatusPaymentPending {
		t.Fatalf("expected status %s, got %s", StatusPaymentPending, resp.Order.Status)
	}
}

func TestCreateOrder_MultiItemRollbackOnSecondFailure(t *testing.T) {
	inv := &countingInventoryClient{failOnProduct: "p2"}
	svc := NewService(
		&mockRepo{},
		&mockUserClient{},
		&mockProductClient{product: &pb.Product{Price: 50}},
		inv,
		&mockPaymentClient{},
		nil,
	)
	_, err := svc.CreateOrder(context.Background(), CreateOrderReq{
		UserID: "u1", Items: []OrderItemInput{
			{ProductID: "p1", Quantity: 1},
			{ProductID: "p2", Quantity: 1},
		},
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if inv.rollbackCalls != 1 {
		t.Fatalf("expected 1 rollback call for p1, got %d", inv.rollbackCalls)
	}
}

func TestGetOrder_NotFound(t *testing.T) {
	svc := NewService(
		&mockRepo{getErr: errors.New("not found")},
		&mockUserClient{},
		&mockProductClient{},
		&countingInventoryClient{},
		&mockPaymentClient{},
		nil,
	)
	_, _, err := svc.GetOrder(context.Background(), "noexist")
	if err == nil {
		t.Fatal("expected error for missing order")
	}
}
