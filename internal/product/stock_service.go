package product

import (
	"context"

	"minimall-lab/internal/kit"
)

type Stock struct {
	ProductID string
	Quantity  int
}

type StockService struct {
	repo    StockRepository
	metrics *Metrics
}

func NewStockService(repo StockRepository, metrics *Metrics) *StockService {
	return &StockService{repo: repo, metrics: metrics}
}

func (s *StockService) SetStock(ctx context.Context, productID string, quantity int) (Stock, error) {
	if err := s.repo.SetStock(ctx, productID, quantity); err != nil {
		s.metrics.Record("stock_set", kit.MetricResultFailure)
		return Stock{}, err
	}
	s.metrics.Record("stock_set", kit.MetricResultSuccess)
	return Stock{ProductID: productID, Quantity: quantity}, nil
}

func (s *StockService) GetStock(ctx context.Context, productID string) (Stock, error) {
	qty, err := s.repo.GetStock(ctx, productID)
	if err != nil {
		s.metrics.Record("stock_get", kit.MetricResultFailure)
		return Stock{}, err
	}
	s.metrics.Record("stock_get", kit.MetricResultSuccess)
	return Stock{ProductID: productID, Quantity: qty}, nil
}

func (s *StockService) DeductStock(ctx context.Context, productID string, quantity int) (Stock, error) {
	qty, err := s.repo.DeductStock(ctx, productID, quantity)
	if err != nil {
		s.metrics.Record("stock_deduct", kit.MetricResultFailure)
		return Stock{}, err
	}
	s.metrics.Record("stock_deduct", kit.MetricResultSuccess)
	return Stock{ProductID: productID, Quantity: qty}, nil
}

func (s *StockService) RollbackStock(ctx context.Context, productID string, quantity int) error {
	err := s.repo.RollbackStock(ctx, productID, quantity)
	if err != nil {
		s.metrics.Record("stock_rollback", kit.MetricResultFailure)
		return err
	}
	s.metrics.Record("stock_rollback", kit.MetricResultSuccess)
	return nil
}
