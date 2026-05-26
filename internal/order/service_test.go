package order

import (
	"context"
	"errors"
	"testing"

	"minimall-lab/internal/kit"
)

type mockRepo struct {
	createErr error
	getOrder  kit.Order
	getItems  []kit.OrderItem
	getErr    error
}

func (m *mockRepo) CreateOrder(ctx context.Context, order kit.Order, items []kit.OrderItem, outboxEvent kit.Event) error {
	return m.createErr
}
func (m *mockRepo) GetOrder(ctx context.Context, orderID string) (kit.Order, []kit.OrderItem, error) {
	return m.getOrder, m.getItems, m.getErr
}
func (m *mockRepo) UpdateStatus(ctx context.Context, orderID, status string) error { return nil }

type mockUserClient struct{ err error }

func (m *mockUserClient) GetUser(ctx context.Context, userID string) error { return m.err }

type mockProductClient struct {
	product map[string]any
	err     error
}

func (m *mockProductClient) GetProduct(ctx context.Context, productID string) (map[string]any, error) {
	return m.product, m.err
}

type countingInventoryClient struct {
	failOnProduct string
	deductCalls   []string
	rollbackCalls int
}

func (m *countingInventoryClient) DeductStock(ctx context.Context, productID string, quantity int) error {
	m.deductCalls = append(m.deductCalls, productID)
	if productID == m.failOnProduct {
		return errors.New("no stock")
	}
	return nil
}
func (m *countingInventoryClient) RollbackStock(ctx context.Context, productID string, quantity int) error {
	m.rollbackCalls++
	return nil
}

type mockPaymentClient struct {
	payment map[string]any
	err     error
}

func (m *mockPaymentClient) CreatePayment(ctx context.Context, orderID string, amount int64) (map[string]any, error) {
	return m.payment, m.err
}

type mockPublisher struct{ published []kit.Event }

func (m *mockPublisher) Publish(subject string, event kit.Event) error {
	m.published = append(m.published, event)
	return nil
}

func TestCreateOrder_UserNotFound(t *testing.T) {
	svc := NewService(
		&mockRepo{},
		&mockUserClient{err: errors.New("not found")},
		&mockProductClient{},
		&countingInventoryClient{},
		&mockPaymentClient{},
		&mockPublisher{},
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
	pay := &mockPaymentClient{payment: map[string]any{"paymentID": "pay-1", "status": "PENDING"}}
	svc := NewService(
		&mockRepo{},
		&mockUserClient{},
		&mockProductClient{product: map[string]any{"price": int64(100)}},
		inv,
		pay,
		&mockPublisher{},
	)
	resp, err := svc.CreateOrder(context.Background(), CreateOrderReq{
		UserID: "u1", Items: []OrderItemInput{{ProductID: "p1", Quantity: 2}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Amount != 200 {
		t.Fatalf("expected amount 200, got %d", resp.Amount)
	}
	if resp.Status != kit.OrderStatusPaymentPending {
		t.Fatalf("expected status %s, got %s", kit.OrderStatusPaymentPending, resp.Status)
	}
}

func TestCreateOrder_MultiItemRollbackOnSecondFailure(t *testing.T) {
	inv := &countingInventoryClient{failOnProduct: "p2"}
	svc := NewService(
		&mockRepo{},
		&mockUserClient{},
		&mockProductClient{product: map[string]any{"price": int64(50)}},
		inv,
		&mockPaymentClient{},
		&mockPublisher{},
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
		&mockPublisher{},
	)
	_, _, err := svc.GetOrder(context.Background(), "noexist")
	if err == nil {
		t.Fatal("expected error for missing order")
	}
}
