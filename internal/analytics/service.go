package analytics

import (
	"context"
	"fmt"
	"log/slog"

	"minimall-lab/internal/events"
	"minimall-lab/internal/kit"
	pb "minimall-protocol/gen/go/pb"
)

// Service is the CQRS query application service (reads + event projection orchestration).
type Service struct {
	repo       Repository
	projector  *Projector
	subscriber kit.EventSubscriber
	metrics    *Metrics
	logger     *slog.Logger
}

func NewService(repo Repository, subscriber kit.EventSubscriber, metrics *Metrics, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &Service{
		repo:       repo,
		projector:  NewProjector(repo, metrics, logger),
		subscriber: subscriber,
		metrics:    metrics,
		logger:     logger,
	}
}

func (s *Service) Start() error {
	return s.subscriber.Subscribe(events.SubjectOrderEvents, kit.ServiceAnalytics, func(msg kit.BusMessage) error {
		return s.projector.Handle(context.Background(), msg)
	})
}

func (s *Service) Overview(ctx context.Context) (int64, int64, int64, error) {
	return s.repo.Overview(ctx)
}

func (s *Service) ListOrders(ctx context.Context, in *pb.OrderQuery) (*pb.ListOrdersResponse, error) {
	q, err := NormalizeOrderQuery(in)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	rows, total, err := s.repo.ListOrders(ctx, q)
	if err != nil {
		return nil, err
	}
	resp := &pb.ListOrdersResponse{
		Total:    total,
		Page:     int32(q.Page),
		PageSize: int32(q.PageSize),
	}
	for _, row := range rows {
		resp.Orders = append(resp.Orders, ToPBOrder(row))
	}
	return resp, nil
}

func (s *Service) ProductSales(ctx context.Context, in *pb.ProductSalesQuery) (*pb.ProductSalesResponse, error) {
	limit := int(in.GetLimit())
	rows, err := s.repo.ProductSales(ctx, limit)
	if err != nil {
		return nil, err
	}
	resp := &pb.ProductSalesResponse{}
	for _, row := range rows {
		resp.Items = append(resp.Items, &pb.ProductSalesStat{
			ProductId: row.ProductID,
			Quantity:  row.Quantity,
			Revenue:   row.Revenue,
		})
	}
	return resp, nil
}

func (s *Service) CDCStatus(ctx context.Context) (*pb.CDCStatusResponse, error) {
	const stream = "order_payment_sync"
	file, pos, updatedAt, found, err := s.repo.CDCCheckpoint(ctx, stream)
	if err != nil {
		return nil, err
	}
	resp := &pb.CDCStatusResponse{StreamName: stream, Active: found}
	if found {
		resp.BinlogFile = file
		resp.BinlogPos = pos
		if updatedAt != nil {
			resp.UpdatedAtUnix = updatedAt.Unix()
		}
	}
	return resp, nil
}

func (s *Service) DailyStats(ctx context.Context, in *pb.DailyStatsQuery) (*pb.DailyStatsResponse, error) {
	q, err := NormalizeDailyStatsQuery(in)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	rows, err := s.repo.DailyStats(ctx, q)
	if err != nil {
		return nil, err
	}
	resp := &pb.DailyStatsResponse{}
	for _, row := range rows {
		resp.Items = append(resp.Items, &pb.DailyStat{
			StatDate:   row.StatDate.Format("2006-01-02"),
			OrderCount: row.OrderCount,
			PaidCount:  row.PaidCount,
			Revenue:    row.Revenue,
		})
	}
	return resp, nil
}
