package inventory

import "context"

type Stock struct {
	ProductID string
	Quantity  int
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) SetStock(ctx context.Context, productID string, quantity int) (Stock, error) {
	if err := s.repo.SetStock(ctx, productID, quantity); err != nil {
		return Stock{}, err
	}
	return Stock{ProductID: productID, Quantity: quantity}, nil
}

func (s *Service) GetStock(ctx context.Context, productID string) (Stock, error) {
	qty, err := s.repo.GetStock(ctx, productID)
	return Stock{ProductID: productID, Quantity: qty}, err
}

func (s *Service) DeductStock(ctx context.Context, productID string, quantity int) (Stock, error) {
	qty, err := s.repo.DeductStock(ctx, productID, quantity)
	if err != nil {
		return Stock{}, err
	}
	return Stock{ProductID: productID, Quantity: qty}, nil
}

func (s *Service) RollbackStock(ctx context.Context, productID string, quantity int) error {
	return s.repo.RollbackStock(ctx, productID, quantity)
}
