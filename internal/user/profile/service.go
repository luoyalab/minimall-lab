package profile

import (
	"context"
	"database/sql"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
	"minimall-lab/internal/user/domain"
)

// Repository is the persistence port for user profile reads/writes.
type Repository interface {
	Upsert(ctx context.Context, userID, nickname string) error
	Get(ctx context.Context, userID string) (nickname string, err error)
}

// Metrics records profile operations.
type Metrics interface {
	Record(op, result string)
}

// Service manages user identity (non-auth profile).
type Service struct {
	repo    Repository
	metrics Metrics
}

func New(repo Repository, metrics Metrics) *Service {
	return &Service{repo: repo, metrics: metrics}
}

func (s *Service) CreateUser(ctx context.Context, userID, nickname string) (domain.User, error) {
	if err := s.repo.Upsert(ctx, userID, nickname); err != nil {
		s.metrics.Record("create", kit.MetricResultFailure)
		return domain.User{}, err
	}
	s.metrics.Record("create", kit.MetricResultSuccess)
	return domain.User{UserID: userID, Nickname: nickname}, nil
}

func (s *Service) GetUser(ctx context.Context, userID string) (domain.User, error) {
	nickname, err := s.repo.Get(ctx, userID)
	if err != nil {
		s.metrics.Record("get", kit.MetricResultFailure)
		if err == sql.ErrNoRows {
			return domain.User{}, errors.ErrUserNotFound.Wrap("user not found", "userID", userID)
		}
		return domain.User{}, err
	}
	s.metrics.Record("get", kit.MetricResultSuccess)
	return domain.User{UserID: userID, Nickname: nickname}, nil
}

func (s *Service) EnsureUser(ctx context.Context, userID string) error {
	if _, err := s.repo.Get(ctx, userID); err != nil {
		if err == sql.ErrNoRows {
			return errors.ErrUserNotFound.Wrap("user not found", "userID", userID)
		}
		return err
	}
	return nil
}
