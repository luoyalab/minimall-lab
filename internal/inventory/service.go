package inventory

import "context"

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) SetStock(ctx context.Context, productID string, quantity int) (map[string]any, error) {
	if err := s.repo.SetStock(ctx, productID, quantity); err != nil {
		return nil, err
	}
	return map[string]any{"productID": productID, "quantity": quantity}, nil
}

func (s *Service) GetStock(ctx context.Context, productID string) (map[string]any, error) {
	qty, err := s.repo.GetStock(ctx, productID)
	return map[string]any{"productID": productID, "quantity": qty}, err
}

func (s *Service) DeductStock(ctx context.Context, productID string, quantity int) (map[string]any, error) {
	qty, err := s.repo.DeductStock(ctx, productID, quantity)
	if err != nil {
		return nil, err
	}
	return map[string]any{"productID": productID, "quantity": qty}, nil
}

func (s *Service) RollbackStock(ctx context.Context, productID string, quantity int) (map[string]any, error) {
	if err := s.repo.RollbackStock(ctx, productID, quantity); err != nil {
		return nil, err
	}
	return map[string]any{"productID": productID}, nil
}
