package user

import (
	"context"
	"database/sql"
	"strings"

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
		if err == sql.ErrNoRows {
			return User{}, errors.ErrUserNotFound.Wrap("user not found", "userID", userID)
		}
		return User{}, err
	}
	s.metrics.Record("get", kit.MetricResultSuccess)
	return User{UserID: userID, Nickname: nickname}, nil
}

func (s *Service) ensureUser(ctx context.Context, userID string) error {
	if _, err := s.repo.Get(ctx, userID); err != nil {
		if err == sql.ErrNoRows {
			return errors.ErrUserNotFound.Wrap("user not found", "userID", userID)
		}
		return err
	}
	return nil
}

func (s *Service) ListAddresses(ctx context.Context, userID string) ([]Address, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, errors.ErrBadRequestErr.Wrap("user_id is required")
	}
	if err := s.ensureUser(ctx, userID); err != nil {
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

func (s *Service) CreateAddress(ctx context.Context, userID, contactName, phone, region, detail string, setDefault bool) (Address, error) {
	userID = strings.TrimSpace(userID)
	if err := s.ensureUser(ctx, userID); err != nil {
		return Address{}, err
	}
	contactName = strings.TrimSpace(contactName)
	phone = strings.TrimSpace(phone)
	region = strings.TrimSpace(region)
	detail = strings.TrimSpace(detail)
	if contactName == "" || phone == "" || region == "" || detail == "" {
		return Address{}, errors.ErrBadRequestErr.Wrap("contact_name/phone/region/detail are required")
	}
	a := Address{
		AddressID:   kit.NewID("adr"),
		UserID:      userID,
		ContactName: contactName,
		Phone:       phone,
		Region:      region,
		Detail:      detail,
	}
	if err := s.repo.CreateAddress(ctx, a, setDefault); err != nil {
		s.metrics.Record("address_create", kit.MetricResultFailure)
		return Address{}, err
	}
	a.IsDefault = setDefault
	s.metrics.Record("address_create", kit.MetricResultSuccess)
	return a, nil
}

func (s *Service) DeleteAddress(ctx context.Context, userID, addressID string) error {
	userID = strings.TrimSpace(userID)
	addressID = strings.TrimSpace(addressID)
	if userID == "" || addressID == "" {
		return errors.ErrBadRequestErr.Wrap("user_id and address_id are required")
	}
	if err := s.ensureUser(ctx, userID); err != nil {
		return err
	}
	if err := s.repo.DeleteAddress(ctx, userID, addressID); err != nil {
		if err == sql.ErrNoRows {
			return errors.ErrNotFoundErr.Wrap("address not found")
		}
		s.metrics.Record("address_delete", kit.MetricResultFailure)
		return err
	}
	s.metrics.Record("address_delete", kit.MetricResultSuccess)
	return nil
}

func (s *Service) SetDefaultAddress(ctx context.Context, userID, addressID string) error {
	userID = strings.TrimSpace(userID)
	addressID = strings.TrimSpace(addressID)
	if userID == "" || addressID == "" {
		return errors.ErrBadRequestErr.Wrap("user_id and address_id are required")
	}
	if err := s.ensureUser(ctx, userID); err != nil {
		return err
	}
	if err := s.repo.SetDefaultAddress(ctx, userID, addressID); err != nil {
		if err == sql.ErrNoRows {
			return errors.ErrNotFoundErr.Wrap("address not found")
		}
		s.metrics.Record("address_default", kit.MetricResultFailure)
		return err
	}
	s.metrics.Record("address_default", kit.MetricResultSuccess)
	return nil
}
