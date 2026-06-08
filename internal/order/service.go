package order

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
	pb "minimall-protocol/gen/go/pb"
)

type Service struct {
	repo      Repository
	users     UserPort
	products  ProductPort
	inventory InventoryPort
	payments  PaymentPort
	flashSale FlashSalePort
	cart      CartPort
	metrics   *Metrics
	logger    *slog.Logger
}

const paymentTimeoutCompensatorLock = "order:job:payment-timeout-compensator"

func NewService(repo Repository, users UserPort, products ProductPort, inventory InventoryPort, payments PaymentPort, flashSale FlashSalePort, cart CartPort, metrics *Metrics) *Service {
	return &Service{
		repo:      repo,
		users:     users,
		products:  products,
		inventory: inventory,
		payments:  payments,
		flashSale: flashSale,
		cart:      cart,
		metrics:   metrics,
		logger:    slog.Default(),
	}
}

type CreateOrderReq struct {
	UserID         string
	ReservationID  string
	Items          []OrderItemInput
	IdempotencyKey string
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
	req.UserID = strings.TrimSpace(req.UserID)
	req.ReservationID = strings.TrimSpace(req.ReservationID)
	req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)
	if req.UserID == "" || req.IdempotencyKey == "" {
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, errors.ErrBadRequestErr.Wrap("user_id/idempotency_key required")
	}
	if existing, items, err := s.repo.GetOrderByIdempotency(ctx, req.IdempotencyKey); err == nil {
		if existing.UserID != req.UserID {
			s.metrics.RecordOrder(kit.MetricResultFailure, 0)
			return nil, errors.ErrConflictErr.Wrap("idempotency key belongs to another user")
		}
		s.metrics.RecordOrder(kit.MetricResultSuccess, existing.Amount)
		return &CreateOrderResp{Order: existing, Items: items}, nil
	}
	if err := s.users.GetUser(ctx, req.UserID); err != nil {
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, errors.ErrUserNotFound.Wrap("user not found", "userID", req.UserID)
	}

	orderID := kit.NewID("ord")
	var amount int64
	var items []OrderItem
	var deducted []OrderItemInput
	var flashRes *pb.FlashSaleReservation

	if req.ReservationID != "" {
		if s.flashSale == nil {
			s.metrics.RecordOrder(kit.MetricResultFailure, 0)
			return nil, errors.ErrBadRequestErr.Wrap("flash sale reservation is not supported")
		}
		val, err := s.flashSale.ValidateReservation(ctx, req.ReservationID, req.UserID)
		if err != nil {
			s.metrics.RecordOrder(kit.MetricResultFailure, 0)
			return nil, err
		}
		if !val.Valid || val.Reservation == nil {
			s.metrics.RecordOrder(kit.MetricResultFailure, 0)
			return nil, errors.ErrBadRequestErr.Wrap("invalid flash sale reservation")
		}
		flashRes = val.Reservation
		if len(req.Items) != 1 {
			s.metrics.RecordOrder(kit.MetricResultFailure, 0)
			return nil, errors.ErrBadRequestErr.Wrap("flash sale order must contain exactly one item")
		}
		if req.Items[0].ProductID != flashRes.ProductId || int32(req.Items[0].Quantity) != flashRes.Quantity {
			s.metrics.RecordOrder(kit.MetricResultFailure, 0)
			return nil, errors.ErrBadRequestErr.Wrap("order items do not match flash sale reservation")
		}
	}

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
		if flashRes != nil {
			price = flashRes.FlashPriceCents
		}
		amount += price * int64(raw.Quantity)
		items = append(items, OrderItem{ProductID: raw.ProductID, Quantity: raw.Quantity, Price: price})
		deducted = append(deducted, raw)
	}

	order := Order{OrderID: orderID, UserID: req.UserID, Amount: amount, Status: StatusStockLocked, IdempotencyKey: req.IdempotencyKey}
	order.ReservationID = req.ReservationID
	outbox, err := outboxOrderCreated(order, items)
	if err != nil {
		s.rollback(ctx, deducted)
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, err
	}
	if err := s.repo.CreateOrder(ctx, order, items, outbox); err != nil {
		s.rollback(ctx, deducted)
		if req.ReservationID != "" {
			_ = s.flashSale.CancelReservation(ctx, req.ReservationID)
		}
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, err
	}

	payment, err := s.payments.CreatePayment(ctx, orderID, amount, req.IdempotencyKey)
	if err != nil {
		s.rollback(ctx, deducted)
		if req.ReservationID != "" {
			_ = s.flashSale.CancelReservation(ctx, req.ReservationID)
		}
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, err
	}

	if err := s.repo.UpdateStatus(ctx, orderID, StatusPaymentPending); err != nil {
		s.rollback(ctx, deducted)
		if req.ReservationID != "" {
			_ = s.flashSale.CancelReservation(ctx, req.ReservationID)
		}
		s.metrics.RecordOrder(kit.MetricResultFailure, 0)
		return nil, err
	}
	order.Status = StatusPaymentPending

	s.metrics.RecordOrder(kit.MetricResultSuccess, amount)
	s.logger.LogAttrs(ctx, slog.LevelInfo, "order created",
		slog.String("orderID", orderID), slog.String("userID", req.UserID), slog.Int64("amount", amount))

	if s.cart != nil {
		if err := s.cart.ClearCart(ctx, req.UserID); err != nil {
			s.logger.Warn("clear cart after order failed", "orderID", orderID, "userID", req.UserID, "error", err)
		}
	}

	return &CreateOrderResp{Order: order, Items: items, Payment: payment}, nil
}

func (s *Service) GetOrder(ctx context.Context, orderID string) (Order, []OrderItem, error) {
	order, items, err := s.repo.GetOrder(ctx, orderID)
	if err != nil {
		return Order{}, nil, errors.ErrOrderNotFound.Wrap("order not found", "orderID", orderID)
	}
	return order, items, nil
}

func (s *Service) ListUserOrders(ctx context.Context, userID, status string, page, pageSize int) ([]Order, int64, error) {
	if userID == "" {
		return nil, 0, errors.ErrBadRequestErr.Wrap("user_id is required")
	}
	return s.repo.ListUserOrders(ctx, userID, status, page, pageSize)
}

func (s *Service) rollback(ctx context.Context, deducted []OrderItemInput) {
	for _, item := range deducted {
		_ = s.inventory.RollbackStock(ctx, item.ProductID, int32(item.Quantity))
	}
}

func (s *Service) HandlePaymentSucceeded(ctx context.Context, orderID string) error {
	order, _, err := s.repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}
	ok, err := s.repo.UpdateStatusIfCurrent(ctx, orderID, StatusPaymentPending, StatusPaid)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if order.ReservationID == "" || s.flashSale == nil {
		return nil
	}
	if err := s.confirmFlashReservationWithRetry(ctx, orderID, order.ReservationID); err != nil {
		s.logger.Warn("async confirm flash reservation failed",
			"orderID", orderID, "reservationID", order.ReservationID, "error", err)
		return err
	}
	return nil
}

func (s *Service) CompensatePaymentTimeout(ctx context.Context, timeout time.Duration, limit int) (int, error) {
	if timeout <= 0 {
		timeout = 15 * time.Minute
	}
	orders, err := s.repo.ListTimedOutPendingOrders(ctx, time.Now().Add(-timeout).Unix(), limit)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, o := range orders {
		ok, err := s.repo.UpdateStatusIfCurrent(ctx, o.OrderID, StatusPaymentPending, StatusCancelled)
		if err != nil {
			s.logger.Warn("mark order cancelled failed", "orderID", o.OrderID, "error", err)
			continue
		}
		if !ok {
			continue
		}
		if err := s.compensateOrder(ctx, o); err != nil {
			s.logger.Warn("initial compensation failed", "orderID", o.OrderID, "error", err)
			_ = s.repo.UpsertCompensationTask(ctx, o.OrderID, TaskTypePaymentTimeout, err.Error(), time.Now().Add(1*time.Minute))
			continue
		}
		count++
	}
	return count, nil
}

func (s *Service) RetryCompensationTasks(ctx context.Context, limit int) (int, error) {
	tasks, err := s.repo.ListDueCompensationTasks(ctx, TaskTypePaymentTimeout, time.Now(), limit)
	if err != nil {
		return 0, err
	}
	done := 0
	for _, task := range tasks {
		order, _, err := s.repo.GetOrder(ctx, task.OrderID)
		if err != nil {
			_ = s.repo.UpsertCompensationTask(ctx, task.OrderID, task.TaskType, err.Error(), time.Now().Add(2*time.Minute))
			continue
		}
		if order.Status != StatusCancelled {
			_ = s.repo.MarkCompensationTaskDone(ctx, task.TaskID)
			done++
			continue
		}
		if err := s.compensateOrder(ctx, order); err != nil {
			delay := time.Duration(task.Attempts+1) * time.Minute
			if delay > 10*time.Minute {
				delay = 10 * time.Minute
			}
			_ = s.repo.UpsertCompensationTask(ctx, task.OrderID, task.TaskType, err.Error(), time.Now().Add(delay))
			continue
		}
		if err := s.repo.MarkCompensationTaskDone(ctx, task.TaskID); err != nil {
			return done, err
		}
		done++
	}
	return done, nil
}

func (s *Service) RunPaymentTimeoutCompensationCycle(ctx context.Context, timeout time.Duration, limit int) (bool, int, int, error) {
	var cancelled, retried int
	acquired, err := s.repo.WithAdvisoryLock(ctx, paymentTimeoutCompensatorLock, func(lockCtx context.Context) error {
		var runErr error
		cancelled, runErr = s.CompensatePaymentTimeout(lockCtx, timeout, limit)
		if runErr != nil {
			return runErr
		}
		retried, runErr = s.RetryCompensationTasks(lockCtx, limit)
		return runErr
	})
	if err != nil {
		s.metrics.RecordCompensatorRun("error", 0, 0)
		return acquired, cancelled, retried, err
	}
	if !acquired {
		s.metrics.RecordCompensatorRun("skipped", 0, 0)
		return false, 0, 0, nil
	}
	s.metrics.RecordCompensatorRun("success", cancelled, retried)
	return true, cancelled, retried, nil
}

func (s *Service) compensateOrder(ctx context.Context, o Order) error {
	_, items, err := s.repo.GetOrder(ctx, o.OrderID)
	if err != nil {
		return fmt.Errorf("load order items: %w", err)
	}
	for _, item := range items {
		if err := s.inventory.RollbackStock(ctx, item.ProductID, int32(item.Quantity)); err != nil {
			return fmt.Errorf("rollback stock %s: %w", item.ProductID, err)
		}
	}
	if o.ReservationID != "" && s.flashSale != nil {
		if err := s.flashSale.CancelReservation(ctx, o.ReservationID); err != nil {
			return fmt.Errorf("cancel reservation %s: %w", o.ReservationID, err)
		}
	}
	return nil
}

func (s *Service) confirmFlashReservationWithRetry(ctx context.Context, orderID, reservationID string) error {
	var err error
	backoff := 150 * time.Millisecond
	for attempt := 1; attempt <= 3; attempt++ {
		err = s.flashSale.ConfirmReservation(ctx, reservationID)
		if err == nil {
			return nil
		}
		s.logger.Warn("confirm flash reservation attempt failed",
			"orderID", orderID, "reservationID", reservationID, "attempt", attempt, "error", err)
		if attempt == 3 {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		backoff *= 2
	}
	return err
}
