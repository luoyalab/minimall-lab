package analytics

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Projector applies domain events to the read model (CQRS write side of query service).
type Projector struct {
	repo    Repository
	metrics *Metrics
	logger  *slog.Logger
}

func NewProjector(repo Repository, metrics *Metrics, logger *slog.Logger) *Projector {
	return &Projector{repo: repo, metrics: metrics, logger: logger}
}

func (p *Projector) Handle(ctx context.Context, msg kit.BusMessage) error {
	switch msg.Type {
	case events.TypeOrderCreated:
		var e pb.OrderCreatedEvent
		if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
			p.logger.Warn("decode order created event", "error", err)
			p.metrics.RecordEventConsumed(events.TypeOrderCreated, kit.MetricResultFailure)
			return nil
		}
		if err := p.repo.UpsertReadModel(ctx, e.OrderId, e.UserId, e.Status, e.Amount); err != nil {
			p.logger.Warn("project order created", "error", err)
			p.metrics.RecordEventConsumed(events.TypeOrderCreated, kit.MetricResultFailure)
			return fmt.Errorf("project order created: %w", err)
		}
		for _, it := range e.Items {
			if it.GetProductId() == "" {
				continue
			}
			if err := p.repo.UpsertOrderItemFromCDC(ctx, e.OrderId, it.GetProductId(), int(it.GetQuantity()), it.GetPrice(), time.Now().UTC()); err != nil {
				p.logger.Warn("project order item", "orderID", e.OrderId, "productID", it.GetProductId(), "error", err)
			}
		}
		if err := p.repo.IncrDailyOrderCreated(ctx, time.Now().UTC()); err != nil {
			p.logger.Warn("daily stats order created", "error", err)
		}
		p.metrics.RecordEventConsumed(events.TypeOrderCreated, kit.MetricResultSuccess)
	case events.TypePaymentSucceeded:
		var e pb.PaymentSucceededEvent
		if err := protojson.Unmarshal(msg.Payload, &e); err != nil {
			p.logger.Warn("decode payment succeeded event", "error", err)
			p.metrics.RecordEventConsumed(events.TypePaymentSucceeded, kit.MetricResultFailure)
			return nil
		}
		if err := p.repo.MarkOrderPaid(ctx, e.OrderId, e.PaymentId, e.Amount); err != nil {
			p.logger.Warn("project payment succeeded", "error", err)
			p.metrics.RecordEventConsumed(events.TypePaymentSucceeded, kit.MetricResultFailure)
			return fmt.Errorf("project payment succeeded: %w", err)
		}
		p.metrics.RecordEventConsumed(events.TypePaymentSucceeded, kit.MetricResultSuccess)
	default:
		p.logger.Debug("ignored event", "type", msg.Type)
	}
	return nil
}
