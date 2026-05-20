package user

import (
	"context"

	"minimall-lab/internal/kit/errors"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateUser(ctx context.Context, userID, nickname string) (map[string]any, error) {
	if err := s.repo.Upsert(ctx, userID, nickname); err != nil {
		return nil, err
	}
	return map[string]any{"userID": userID, "nickname": nickname}, nil
}

func (s *Service) GetUser(ctx context.Context, userID string) (map[string]any, error) {
	nickname, err := s.repo.Get(ctx, userID)
	if err != nil {
		return nil, errors.ErrUserNotFound.Wrap("user not found", "userID", userID)
	}
	return map[string]any{"userID": userID, "nickname": nickname}, nil
}
