package address

import (
	"context"
	"strings"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
	"minimall-lab/internal/user/domain"
)

type Repository interface {
	ListAddresses(ctx context.Context, userID string) ([]domain.Address, error)
	CreateAddress(ctx context.Context, a domain.Address, setDefault bool) error
	DeleteAddress(ctx context.Context, userID, addressID string) error
	SetDefaultAddress(ctx context.Context, userID, addressID string) error
}

type Metrics interface {
	Record(op, result string)
}

type UserGuard func(ctx context.Context, userID string) error

type Service struct {
	repo    Repository
	metrics Metrics
	guard   UserGuard
}

func New(repo Repository, metrics Metrics, guard UserGuard) *Service {
	return &Service{repo: repo, metrics: metrics, guard: guard}
}

func (s *Service) List(ctx context.Context, userID string) ([]domain.Address, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, errors.ErrBadRequestErr.Wrap("user_id is required")
	}
	if err := s.guard(ctx, userID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListAddresses(ctx, userID)
	if err != nil {
		s.metrics.Record("address_list", kit.MetricResultFailure)
		return nil, err
	}
	s.metrics.Record("address_list", kit.MetricResultSuccess)
	return items, nil
}

func (s *Service) Create(ctx context.Context, userID, contactName, phone, region, detail string, setDefault bool) (domain.Address, error) {
	userID = strings.TrimSpace(userID)
	if err := s.guard(ctx, userID); err != nil {
		return domain.Address{}, err
	}
	contactName = strings.TrimSpace(contactName)
	phone = strings.TrimSpace(phone)
	region = strings.TrimSpace(region)
	detail = strings.TrimSpace(detail)
	if contactName == "" || phone == "" || region == "" || detail == "" {
		return domain.Address{}, errors.ErrBadRequestErr.Wrap("contact_name/phone/region/detail are required")
	}
	a := domain.Address{
		AddressID: kit.NewID("addr"), UserID: userID,
		ContactName: contactName, Phone: phone, Region: region, Detail: detail,
	}
	if err := s.repo.CreateAddress(ctx, a, setDefault); err != nil {
		s.metrics.Record("address_create", kit.MetricResultFailure)
		return domain.Address{}, err
	}
	s.metrics.Record("address_create", kit.MetricResultSuccess)
	return a, nil
}

func (s *Service) Delete(ctx context.Context, userID, addressID string) error {
	if err := s.guard(ctx, userID); err != nil {
		return err
	}
	if err := s.repo.DeleteAddress(ctx, userID, addressID); err != nil {
		s.metrics.Record("address_delete", kit.MetricResultFailure)
		return err
	}
	s.metrics.Record("address_delete", kit.MetricResultSuccess)
	return nil
}

func (s *Service) SetDefault(ctx context.Context, userID, addressID string) error {
	if err := s.guard(ctx, userID); err != nil {
		return err
	}
	if err := s.repo.SetDefaultAddress(ctx, userID, addressID); err != nil {
		s.metrics.Record("address_default", kit.MetricResultFailure)
		return err
	}
	s.metrics.Record("address_default", kit.MetricResultSuccess)
	return nil
}
