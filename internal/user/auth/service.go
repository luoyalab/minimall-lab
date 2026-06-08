package auth

import (
	"context"
	"database/sql"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
	"minimall-lab/internal/user/domain"
)

// Repository persists credentials.
type Repository interface {
	CreateAuthUser(ctx context.Context, userID, username, nickname, passwordHash string) error
	GetAuthByUsername(ctx context.Context, username string) (userID, nickname, passwordHash string, err error)
}

type Metrics interface {
	Record(op, result string)
}

type duplicateChecker func(error) bool

// Service handles registration and login.
type Service struct {
	repo       Repository
	metrics    Metrics
	isDuplicate duplicateChecker
}

func New(repo Repository, metrics Metrics, isDuplicate duplicateChecker) *Service {
	return &Service{repo: repo, metrics: metrics, isDuplicate: isDuplicate}
}

func (s *Service) Register(ctx context.Context, username, password, nickname string) (domain.User, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	nickname = strings.TrimSpace(nickname)
	if username == "" || password == "" {
		return domain.User{}, errors.ErrBadRequestErr.Wrap("username and password are required")
	}
	if nickname == "" {
		nickname = username
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		s.metrics.Record("register", kit.MetricResultFailure)
		return domain.User{}, err
	}
	userID := kit.NewID("usr")
	if err := s.repo.CreateAuthUser(ctx, userID, username, nickname, string(hash)); err != nil {
		s.metrics.Record("register", kit.MetricResultFailure)
		if s.isDuplicate != nil && s.isDuplicate(err) {
			return domain.User{}, errors.ErrConflictErr.Wrap("username already exists")
		}
		return domain.User{}, err
	}
	s.metrics.Record("register", kit.MetricResultSuccess)
	return domain.User{UserID: userID, Nickname: nickname, Username: username}, nil
}

func (s *Service) Login(ctx context.Context, username, password string) (domain.User, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	if username == "" || password == "" {
		return domain.User{}, errors.ErrBadRequestErr.Wrap("username and password are required")
	}
	userID, nickname, hash, err := s.repo.GetAuthByUsername(ctx, username)
	if err != nil {
		s.metrics.Record("login", kit.MetricResultFailure)
		if err == sql.ErrNoRows {
			return domain.User{}, errors.ErrUnauthorized.Wrap("invalid username or password")
		}
		return domain.User{}, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		s.metrics.Record("login", kit.MetricResultFailure)
		return domain.User{}, errors.ErrUnauthorized.Wrap("invalid username or password")
	}
	s.metrics.Record("login", kit.MetricResultSuccess)
	return domain.User{UserID: userID, Nickname: nickname, Username: username}, nil
}
