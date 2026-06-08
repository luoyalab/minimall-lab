package flashsale

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"minimall-lab/internal/kit"
	"minimall-lab/internal/kit/errors"
)

type Service struct {
	repo   Repository
	cache  *StockCache
	metrics *Metrics
	logger *slog.Logger
}

func NewService(repo Repository, cache *StockCache, metrics *Metrics) *Service {
	return &Service{
		repo:    repo,
		cache:   cache,
		metrics: metrics,
		logger:  slog.Default(),
	}
}

type CreateActivityInput struct {
	Title      string
	StartUnix  int64
	EndUnix    int64
	SKUs       []ActivitySKU
}

func (s *Service) CreateActivity(ctx context.Context, in CreateActivityInput) (Activity, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return Activity{}, errors.ErrBadRequestErr.Wrap("title is required")
	}
	if in.EndUnix <= in.StartUnix {
		return Activity{}, errors.ErrBadRequestErr.Wrap("end must be after start")
	}
	if len(in.SKUs) == 0 {
		return Activity{}, errors.ErrBadRequestErr.Wrap("at least one sku is required")
	}

	start := time.Unix(in.StartUnix, 0).UTC()
	end := time.Unix(in.EndUnix, 0).UTC()
	a := Activity{
		ActivityID: kit.NewID("fsa"),
		Title:      in.Title,
		Status:     StatusDraft,
		StartAt:    start,
		EndAt:      end,
	}
	for _, sku := range in.SKUs {
		sku.ProductID = strings.TrimSpace(sku.ProductID)
		if sku.ProductID == "" || sku.TotalQuota <= 0 || sku.FlashPriceCents <= 0 {
			return Activity{}, errors.ErrBadRequestErr.Wrap("invalid sku")
		}
		if sku.LimitPerUser <= 0 {
			sku.LimitPerUser = 1
		}
		sku.ActivityID = a.ActivityID
		a.SKUs = append(a.SKUs, sku)
	}
	if err := s.repo.CreateActivity(ctx, a); err != nil {
		return Activity{}, err
	}
	s.metrics.Record("create_activity", "success")
	return s.repo.GetActivity(ctx, a.ActivityID)
}

func (s *Service) PublishActivity(ctx context.Context, activityID string) (Activity, error) {
	activityID = strings.TrimSpace(activityID)
	a, err := s.repo.GetActivity(ctx, activityID)
	if err != nil {
		return Activity{}, err
	}
	if a.Status == StatusEnded {
		return Activity{}, errors.ErrFlashSaleNotActive
	}
	if err := s.repo.PublishActivity(ctx, activityID); err != nil {
		return Activity{}, err
	}
	a.Status = StatusPublished
	if s.cache == nil {
		return Activity{}, errors.ErrFlashSaleUnavailable
	}
	if err := s.cache.PublishActivity(ctx, a); err != nil {
		s.logger.Error("publish redis stock", "activity_id", activityID, "error", err)
		return Activity{}, errors.ErrFlashSaleUnavailable.Wrap("failed to warm redis stock")
	}
	if err := s.repo.SetStorefrontActivity(ctx, activityID); err != nil {
		s.logger.Warn("set storefront activity", "activity_id", activityID, "error", err)
	}
	s.metrics.Record("publish_activity", "success")
	return s.enrichRemaining(ctx, a)
}

func (s *Service) GetStorefrontActivity(ctx context.Context) (Activity, bool, error) {
	a, ok, err := s.repo.GetStorefrontActivity(ctx)
	if err != nil || !ok {
		return Activity{}, false, err
	}
	a, err = s.enrichRemaining(ctx, a)
	return a, true, err
}

func (s *Service) GetActivity(ctx context.Context, activityID string) (Activity, error) {
	activityID = strings.TrimSpace(activityID)
	if activityID == "" {
		return Activity{}, errors.ErrBadRequestErr.Wrap("activity_id is required")
	}
	a, err := s.repo.GetActivity(ctx, activityID)
	if err != nil {
		return Activity{}, err
	}
	return s.enrichRemaining(ctx, a)
}

func (s *Service) enrichRemaining(ctx context.Context, a Activity) (Activity, error) {
	for i := range a.SKUs {
		rem := a.SKUs[i].TotalQuota - a.SKUs[i].SoldCount
		if rem < 0 {
			rem = 0
		}
		if a.Status == StatusPublished && s.cache != nil {
			if redisRem, ok, err := s.cache.Remaining(ctx, a.ActivityID, a.SKUs[i].ProductID); err == nil && ok {
				rem = redisRem
			}
		}
		a.SKUs[i].Remaining = rem
	}
	return a, nil
}

func (s *Service) assertActive(a Activity, now time.Time) error {
	if a.Status != StatusPublished {
		return errors.ErrFlashSaleNotActive
	}
	if now.Before(a.StartAt) || now.After(a.EndAt) {
		return errors.ErrFlashSaleNotActive
	}
	return nil
}

type TryReserveInput struct {
	ActivityID     string
	ProductID      string
	UserID         string
	Quantity       int32
	IdempotencyKey string
}

func (s *Service) TryReserve(ctx context.Context, in TryReserveInput) (Reservation, error) {
	in.ActivityID = strings.TrimSpace(in.ActivityID)
	in.ProductID = strings.TrimSpace(in.ProductID)
	in.UserID = strings.TrimSpace(in.UserID)
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)

	if in.ActivityID == "" || in.ProductID == "" || in.UserID == "" || in.IdempotencyKey == "" {
		return Reservation{}, errors.ErrBadRequestErr.Wrap("activity_id/product_id/user_id/idempotency_key required")
	}
	if in.Quantity <= 0 {
		in.Quantity = 1
	}

	now := time.Now().UTC()
	s.reconcileExpiredReservations(ctx, now)

	if existing, err := s.repo.GetReservationByIdempotency(ctx, in.IdempotencyKey); err == nil {
		s.metrics.Record("try_reserve", "idempotent_db")
		return existing, nil
	}
	if active, err := s.repo.GetActiveUserReservation(ctx, in.ActivityID, in.ProductID, in.UserID); err == nil {
		s.metrics.Record("try_reserve", "active_exists")
		return active, nil
	}

	a, err := s.repo.GetActivity(ctx, in.ActivityID)
	if err != nil {
		return Reservation{}, err
	}
	if err := s.assertActive(a, now); err != nil {
		return Reservation{}, err
	}

	sku, err := s.repo.GetSKU(ctx, in.ActivityID, in.ProductID)
	if err != nil {
		return Reservation{}, err
	}
	if s.cache == nil {
		return Reservation{}, errors.ErrFlashSaleUnavailable
	}

	resID := kit.NewID("fsr")
	result, rid, err := s.tryReserveRedis(ctx, in, resID, sku.LimitPerUser)
	if err != nil {
		return Reservation{}, err
	}
	if result == ReserveIdempotent {
		if rid == "" {
			rid = resID
		}
		if existing, err := s.repo.GetReservation(ctx, rid); err == nil {
			s.metrics.Record("try_reserve", "idempotent_redis")
			return existing, nil
		}
		if existing, err := s.repo.GetReservationByIdempotency(ctx, in.IdempotencyKey); err == nil {
			return existing, nil
		}
	}
	switch result {
	case ReserveSoldOut:
		s.metrics.Record("try_reserve", "sold_out")
		return Reservation{}, errors.ErrFlashSaleSoldOut
	case ReserveUserLimit:
		if active, err := s.repo.GetActiveUserReservation(ctx, in.ActivityID, in.ProductID, in.UserID); err == nil {
			s.metrics.Record("try_reserve", "user_limit_active")
			return active, nil
		}
		s.metrics.Record("try_reserve", "user_limit")
		return Reservation{}, errors.ErrFlashSaleUserLimit
	case ReserveNotLoaded:
		s.metrics.Record("try_reserve", "not_loaded")
		return Reservation{}, errors.ErrFlashSaleUnavailable.Wrap("redis stock not loaded; publish activity first")
	}

	if rid != "" {
		resID = rid
	}
	expires := now.Add(defaultReserveTTL)
	res := Reservation{
		ReservationID:   resID,
		ActivityID:      in.ActivityID,
		ProductID:       in.ProductID,
		UserID:          in.UserID,
		Quantity:        in.Quantity,
		FlashPriceCents: sku.FlashPriceCents,
		Status:          ResStatusReserved,
		IdempotencyKey:  in.IdempotencyKey,
		ExpiresAt:       expires,
	}
	if err := s.repo.CreateReservation(ctx, res); err != nil {
		_ = s.cache.Rollback(ctx, in.ActivityID, in.ProductID, in.UserID, in.IdempotencyKey, in.Quantity)
		if existing, e2 := s.repo.GetReservationByIdempotency(ctx, in.IdempotencyKey); e2 == nil {
			return existing, nil
		}
		return Reservation{}, err
	}
	if err := s.repo.IncrSoldCount(ctx, in.ActivityID, in.ProductID, in.Quantity); err != nil {
		s.logger.Warn("incr sold_count", "error", err)
	}
	s.metrics.Record("try_reserve", "success")
	return res, nil
}

func (s *Service) ConfirmReservation(ctx context.Context, reservationID string) (Reservation, error) {
	reservationID = strings.TrimSpace(reservationID)
	res, err := s.repo.GetReservation(ctx, reservationID)
	if err != nil {
		return Reservation{}, err
	}
	if res.Status != ResStatusReserved {
		return res, nil
	}
	if time.Now().After(res.ExpiresAt) {
		return Reservation{}, errors.ErrFlashSaleNotActive.Wrap("reservation expired")
	}
	if err := s.repo.UpdateReservationStatus(ctx, reservationID, ResStatusConfirmed); err != nil {
		return Reservation{}, err
	}
	res.Status = ResStatusConfirmed
	s.metrics.Record("confirm_reservation", "success")
	return res, nil
}

func (s *Service) CancelReservation(ctx context.Context, reservationID string) (Reservation, error) {
	reservationID = strings.TrimSpace(reservationID)
	res, err := s.repo.GetReservation(ctx, reservationID)
	if err != nil {
		return Reservation{}, err
	}
	if res.Status != ResStatusReserved {
		return res, nil
	}
	if s.cache != nil {
		_ = s.cache.Rollback(ctx, res.ActivityID, res.ProductID, res.UserID, res.IdempotencyKey, res.Quantity)
	}
	_ = s.repo.DecrSoldCount(ctx, res.ActivityID, res.ProductID, res.Quantity)
	if err := s.repo.UpdateReservationStatus(ctx, reservationID, ResStatusCancelled); err != nil {
		return Reservation{}, err
	}
	res.Status = ResStatusCancelled
	s.metrics.Record("cancel_reservation", "success")
	return res, nil
}

func (s *Service) tryReserveRedis(ctx context.Context, in TryReserveInput, resID string, userLimit int32) (ReserveResult, string, error) {
	result, rid, err := s.cache.TryReserve(ctx, in.ActivityID, in.ProductID, in.UserID, in.IdempotencyKey, resID, in.Quantity, userLimit, defaultReserveTTL)
	if err != nil {
		return 0, "", err
	}
	if result != ReserveUserLimit {
		return result, rid, nil
	}
	if _, err := s.repo.GetActiveUserReservation(ctx, in.ActivityID, in.ProductID, in.UserID); err == nil {
		return result, rid, nil
	}
	_ = s.cache.ResetUserPurchase(ctx, in.ActivityID, in.ProductID, in.UserID)
	return s.cache.TryReserve(ctx, in.ActivityID, in.ProductID, in.UserID, in.IdempotencyKey, resID, in.Quantity, userLimit, defaultReserveTTL)
}

func (s *Service) reconcileExpiredReservations(ctx context.Context, now time.Time) {
	stale, err := s.repo.ListStaleReservations(ctx, now)
	if err != nil {
		return
	}
	for _, res := range stale {
		if s.cache != nil {
			_ = s.cache.Rollback(ctx, res.ActivityID, res.ProductID, res.UserID, res.IdempotencyKey, res.Quantity)
		}
	}
	if len(stale) > 0 {
		if n, err := s.repo.ExpireStaleReservations(ctx, now); err == nil && n > 0 {
			s.logger.Info("expired flash reservations", "count", n)
		}
	}
}

func (s *Service) ValidateReservation(ctx context.Context, reservationID, userID string) (Reservation, bool, error) {
	reservationID = strings.TrimSpace(reservationID)
	userID = strings.TrimSpace(userID)
	res, err := s.repo.GetReservation(ctx, reservationID)
	if err != nil {
		return Reservation{}, false, err
	}
	if userID != "" && res.UserID != userID {
		return Reservation{}, false, nil
	}
	if res.Status != ResStatusReserved && res.Status != ResStatusConfirmed {
		return res, false, nil
	}
	if res.Status == ResStatusReserved && time.Now().After(res.ExpiresAt) {
		return res, false, nil
	}
	return res, true, nil
}
