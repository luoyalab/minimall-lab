package order

import (
	"context"
	"errors"
	"testing"
	"time"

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
func (m *mockRepo) UpdateStatusIfCurrent(ctx context.Context, orderID, fromStatus, toStatus string) (bool, error) {
	return true, nil
}
func (m *mockRepo) WithAdvisoryLock(ctx context.Context, lockName string, fn func(context.Context) error) (bool, error) {
	if fn != nil {
		if err := fn(ctx); err != nil {
			return true, err
		}
	}
	return true, nil
}
func (m *mockRepo) ListTimedOutPendingOrders(ctx context.Context, createdBeforeUnix int64, limit int) ([]Order, error) {
	return nil, nil
}
func (m *mockRepo) ListUserOrders(ctx context.Context, userID, status string, page, pageSize int) ([]Order, int64, error) {
	return nil, 0, nil
}
func (m *mockRepo) UpsertCompensationTask(ctx context.Context, orderID, taskType, lastError string, nextAttemptAt time.Time) error {
	return nil
}
func (m *mockRepo) ListDueCompensationTasks(ctx context.Context, taskType string, now time.Time, limit int) ([]CompensationTask, error) {
	return nil, nil
}
func (m *mockRepo) MarkCompensationTaskDone(ctx context.Context, taskID int64) error { return nil }

type mockUserClient struct{ err error }

func (m *mockUserClient) GetUser(ctx context.Context, userID string) error { return m.err }

type mockProductClient struct {
	product ProductQuote
	err     error
}

func (m *mockProductClient) GetProduct(ctx context.Context, productID string) (ProductQuote, error) {
	if m.err != nil {
		return ProductQuote{}, m.err
	}
	p := m.product
	if p.ID == "" {
		p.ID = productID
	}
	return p, nil
}

type mockInventoryClient struct {
	failOnProduct string
	deductCalls   []string
	rollbackCalls int
}

func (m *mockInventoryClient) DeductStock(ctx context.Context, productID string, quantity int32) error {
	m.deductCalls = append(m.deductCalls, productID)
	if productID == m.failOnProduct {
		return errors.New("no stock")
	}
	return nil
}

func (m *mockInventoryClient) RollbackStock(ctx context.Context, productID string, quantity int32) error {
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

type mockCartClient struct {
	cleared []string
	err     error
}

func (m *mockCartClient) ClearCart(ctx context.Context, userID string) error {
	if m.err != nil {
		return m.err
	}
	m.cleared = append(m.cleared, userID)
	return nil
}

func TestCreateOrder_UserNotFound(t *testing.T) {
	svc := NewService(
		&mockRepo{},
		&mockUserClient{err: errors.New("not found")},
		&mockProductClient{},
		&mockInventoryClient{},
		&mockPaymentClient{},
		nil,
		nil,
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
	pay := mockPaymentClient{payment: &pb.Payment{PaymentId: "pay-1", Status: "PENDING"}}
	svc := NewService(
		&mockRepo{},
		&mockUserClient{},
		&mockProductClient{product: ProductQuote{Price: 100}},
		&mockInventoryClient{},
		&pay,
		nil,
		nil,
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

func TestCreateOrder_ClearsCart(t *testing.T) {
	cart := &mockCartClient{}
	pay := mockPaymentClient{payment: &pb.Payment{PaymentId: "pay-1", Status: "PENDING"}}
	svc := NewService(
		&mockRepo{},
		&mockUserClient{},
		&mockProductClient{product: ProductQuote{Price: 100}},
		&mockInventoryClient{},
		&pay,
		nil,
		cart,
		nil,
	)
	_, err := svc.CreateOrder(context.Background(), CreateOrderReq{
		UserID: "u1", Items: []OrderItemInput{{ProductID: "p1", Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cart.cleared) != 1 || cart.cleared[0] != "u1" {
		t.Fatalf("expected cart cleared for u1, got %v", cart.cleared)
	}
}

func TestCreateOrder_MultiItemRollbackOnSecondFailure(t *testing.T) {
	inv := &mockInventoryClient{failOnProduct: "p2"}
	svc := NewService(
		&mockRepo{},
		&mockUserClient{},
		&mockProductClient{product: ProductQuote{Price: 50}},
		inv,
		&mockPaymentClient{},
		nil,
		nil,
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
		&mockInventoryClient{},
		&mockPaymentClient{},
		nil,
		nil,
		nil,
	)
	_, _, err := svc.GetOrder(context.Background(), "noexist")
	if err == nil {
		t.Fatal("expected error for missing order")
	}
}
