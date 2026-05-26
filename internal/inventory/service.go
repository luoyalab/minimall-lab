package inventory

import (
	"context"

	"minimall-lab/internal/kit"
)

type Stock struct {
	ProductID string
	Quantity  int
}

type Service struct {
	repo    Repository
	metrics *Metrics
}

func NewService(repo Repository, metrics *Metrics) *Service {
	return &Service{repo: repo, metrics: metrics}
}

func (s *Service) SetStock(ctx context.Context, productID string, quantity int) (Stock, error) {
	if err := s.repo.SetStock(ctx, productID, quantity); err != nil {
		s.metrics.Record("set", kit.MetricResultFailure)
		return Stock{}, err
	}
	s.metrics.Record("set", kit.MetricResultSuccess)
	return Stock{ProductID: productID, Quantity: quantity}, nil
}

func (s *Service) GetStock(ctx context.Context, productID string) (Stock, error) {
	qty, err := s.repo.GetStock(ctx, productID)
	if err != nil {
		s.metrics.Record("get", kit.MetricResultFailure)
		return Stock{}, err
	}
	s.metrics.Record("get", kit.MetricResultSuccess)
	return Stock{ProductID: productID, Quantity: qty}, nil
}

func (s *Service) DeductStock(ctx context.Context, productID string, quantity int) (Stock, error) {
	qty, err := s.repo.DeductStock(ctx, productID, quantity)
	if err != nil {
		s.metrics.Record("deduct", kit.MetricResultFailure)
		return Stock{}, err
	}
	s.metrics.Record("deduct", kit.MetricResultSuccess)
	return Stock{ProductID: productID, Quantity: qty}, nil
}

func (s *Service) RollbackStock(ctx context.Context, productID string, quantity int) error {
	err := s.repo.RollbackStock(ctx, productID, quantity)
	if err != nil {
		s.metrics.Record("rollback", kit.MetricResultFailure)
		return err
	}
	s.metrics.Record("rollback", kit.MetricResultSuccess)
	return nil
}
