package order

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"minimall-lab/internal/kit"
)

type concurrentRepo struct {
	mu     sync.Mutex
	status string
	order  Order
	items  []OrderItem
}

func (r *concurrentRepo) CreateOrder(ctx context.Context, order Order, items []OrderItem, outbox kit.OutboxMessage) error {
	return nil
}
func (r *concurrentRepo) GetOrder(ctx context.Context, orderID string) (Order, []OrderItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.order, append([]OrderItem(nil), r.items...), nil
}
func (r *concurrentRepo) GetOrderByIdempotency(ctx context.Context, key string) (Order, []OrderItem, error) {
	return Order{}, nil, nil
}
func (r *concurrentRepo) UpdateStatus(ctx context.Context, orderID, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status = status
	r.order.Status = status
	return nil
}
func (r *concurrentRepo) UpdateStatusIfCurrent(ctx context.Context, orderID, fromStatus, toStatus string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.status != fromStatus {
		return false, nil
	}
	r.status = toStatus
	r.order.Status = toStatus
	return true, nil
}
func (r *concurrentRepo) WithAdvisoryLock(ctx context.Context, lockName string, fn func(context.Context) error) (bool, error) {
	if fn != nil {
		if err := fn(ctx); err != nil {
			return true, err
		}
	}
	return true, nil
}
func (r *concurrentRepo) ListTimedOutPendingOrders(ctx context.Context, createdBeforeUnix int64, limit int) ([]Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.status != StatusPaymentPending {
		return nil, nil
	}
	return []Order{r.order}, nil
}
func (r *concurrentRepo) ListUserOrders(ctx context.Context, userID, status string, page, pageSize int) ([]Order, int64, error) {
	return nil, 0, nil
}
func (r *concurrentRepo) UpsertCompensationTask(ctx context.Context, orderID, taskType, lastError string, nextAttemptAt time.Time) error {
	return nil
}
func (r *concurrentRepo) ListDueCompensationTasks(ctx context.Context, taskType string, now time.Time, limit int) ([]CompensationTask, error) {
	return nil, nil
}
func (r *concurrentRepo) MarkCompensationTaskDone(ctx context.Context, taskID int64) error {
	return nil
}

type countingInventory struct{ rollback int64 }

func (i *countingInventory) DeductStock(ctx context.Context, productID string, quantity int32) error {
	return nil
}
func (i *countingInventory) RollbackStock(ctx context.Context, productID string, quantity int32) error {
	atomic.AddInt64(&i.rollback, 1)
	return nil
}

func TestCompensatePaymentTimeout_ConcurrentSingleExecution(t *testing.T) {
	repo := &concurrentRepo{
		status: StatusPaymentPending,
		order:  Order{OrderID: "ord-1", Status: StatusPaymentPending},
		items:  []OrderItem{{ProductID: "p1", Quantity: 1, Price: 100}},
	}
	inv := &countingInventory{}
	svc := &Service{repo: repo, inventory: inv}

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = svc.CompensatePaymentTimeout(context.Background(), time.Minute, 10)
		}()
	}
	wg.Wait()

	if got := atomic.LoadInt64(&inv.rollback); got != 1 {
		t.Fatalf("expected rollback exactly once, got %d", got)
	}
}
