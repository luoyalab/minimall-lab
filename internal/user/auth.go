package user

import (
	"context"
	"database/sql"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

func (s *Service) Register(ctx context.Context, username, password, nickname string) (User, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	nickname = strings.TrimSpace(nickname)
	if username == "" || password == "" {
		return User{}, errors.ErrBadRequestErr.Wrap("username and password are required")
	}
	if nickname == "" {
		nickname = username
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		s.metrics.Record("register", kit.MetricResultFailure)
		return User{}, err
	}
	userID := kit.NewID("usr")
	if err := s.repo.CreateAuthUser(ctx, userID, username, nickname, string(hash)); err != nil {
		s.metrics.Record("register", kit.MetricResultFailure)
		if isDuplicateEntry(err) {
			return User{}, errors.ErrConflictErr.Wrap("username already exists")
		}
		return User{}, err
	}
	s.metrics.Record("register", kit.MetricResultSuccess)
	return User{UserID: userID, Nickname: nickname, Username: username}, nil
}

func (s *Service) Login(ctx context.Context, username, password string) (User, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	if username == "" || password == "" {
		return User{}, errors.ErrBadRequestErr.Wrap("username and password are required")
	}
	userID, nickname, hash, err := s.repo.GetAuthByUsername(ctx, username)
	if err != nil {
		s.metrics.Record("login", kit.MetricResultFailure)
		if err == sql.ErrNoRows {
			return User{}, errors.ErrUnauthorized.Wrap("invalid username or password")
		}
		return User{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		s.metrics.Record("login", kit.MetricResultFailure)
		return User{}, errors.ErrUnauthorized.Wrap("invalid username or password")
	}
	s.metrics.Record("login", kit.MetricResultSuccess)
	return User{UserID: userID, Nickname: nickname, Username: username}, nil
}
