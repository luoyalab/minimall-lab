package user

import (
	"context"

	"minimall-lab/internal/kit/errors"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) CreateUser(ctx context.Context, userID, nickname string) (User, error) {
	if err := s.repo.Upsert(ctx, userID, nickname); err != nil {
		return User{}, err
	}
	return User{UserID: userID, Nickname: nickname}, nil
}

func (s *Service) GetUser(ctx context.Context, userID string) (User, error) {
	nickname, err := s.repo.Get(ctx, userID)
	if err != nil {
		return User{}, errors.ErrUserNotFound.Wrap("user not found", "userID", userID)
	}
	return User{UserID: userID, Nickname: nickname}, nil
}
