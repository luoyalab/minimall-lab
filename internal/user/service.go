package user

import (
	"context"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

type Service struct {
	repo    Repository
	metrics *Metrics
}

func NewService(repo Repository, metrics *Metrics) *Service {
	return &Service{repo: repo, metrics: metrics}
}

func (s *Service) CreateUser(ctx context.Context, userID, nickname string) (User, error) {
	if err := s.repo.Upsert(ctx, userID, nickname); err != nil {
		s.metrics.Record("create", kit.MetricResultFailure)
		return User{}, err
	}
	s.metrics.Record("create", kit.MetricResultSuccess)
	return User{UserID: userID, Nickname: nickname}, nil
}

func (s *Service) GetUser(ctx context.Context, userID string) (User, error) {
	nickname, err := s.repo.Get(ctx, userID)
	if err != nil {
		s.metrics.Record("get", kit.MetricResultFailure)
		return User{}, errors.ErrUserNotFound.Wrap("user not found", "userID", userID)
	}
	s.metrics.Record("get", kit.MetricResultSuccess)
	return User{UserID: userID, Nickname: nickname}, nil
}
