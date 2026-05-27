package analytics

import (
	"fmt"
	"strings"
	"time"

	pb "minimall-protocol/gen/go/pb"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100

	sortByCreatedAt = "created_at"
	sortByAmount    = "amount"
	sortByStatus    = "status"

	sortAsc  = "asc"
	sortDesc = "desc"
)

// OrderReadModel is the query-side projection row.
type OrderReadModel struct {
	OrderID   string
	UserID    string
	Amount    int64
	Status    string
	PaymentID string
	CreatedAt time.Time
	PaidAt    *time.Time
}

// OrderQuery is the normalized list/filter request.
type OrderQuery struct {
	UserID      string
	Status      string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	SortBy      string
	SortOrder   string
	Page        int
	PageSize    int
}

// DailyStatsQuery is the normalized date-range request for aggregates.
type DailyStatsQuery struct {
	FromDate time.Time
	ToDate   time.Time
}

func NormalizeOrderQuery(in *pb.OrderQuery) (OrderQuery, error) {
	if in == nil {
		in = &pb.OrderQuery{}
	}
	q := OrderQuery{
		UserID:    strings.TrimSpace(in.UserId),
		Status:    strings.TrimSpace(in.Status),
		SortBy:    strings.TrimSpace(in.SortBy),
		SortOrder: strings.TrimSpace(strings.ToLower(in.SortOrder)),
		Page:      int(in.Page),
		PageSize:  int(in.PageSize),
	}
	if q.SortBy == "" {
		q.SortBy = sortByCreatedAt
	}
	if q.SortOrder == "" {
		q.SortOrder = sortDesc
	}
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = defaultPageSize
	}
	if q.PageSize > maxPageSize {
		q.PageSize = maxPageSize
	}
	switch q.SortBy {
	case sortByCreatedAt, sortByAmount, sortByStatus:
	default:
		return OrderQuery{}, fmt.Errorf("invalid sort_by: %s", q.SortBy)
	}
	switch q.SortOrder {
	case sortAsc, sortDesc:
	default:
		return OrderQuery{}, fmt.Errorf("invalid sort_order: %s", q.SortOrder)
	}
	if in.CreatedFromUnix > 0 {
		t := time.Unix(in.CreatedFromUnix, 0).UTC()
		q.CreatedFrom = &t
	}
	if in.CreatedToUnix > 0 {
		t := time.Unix(in.CreatedToUnix, 0).UTC()
		q.CreatedTo = &t
	}
	if q.CreatedFrom != nil && q.CreatedTo != nil && q.CreatedFrom.After(*q.CreatedTo) {
		return OrderQuery{}, fmt.Errorf("created_from must be before created_to")
	}
	return q, nil
}

func NormalizeDailyStatsQuery(in *pb.DailyStatsQuery) (DailyStatsQuery, error) {
	if in == nil {
		in = &pb.DailyStatsQuery{}
	}
	now := time.Now().UTC()
	to := now
	from := now.AddDate(0, 0, -6)
	if s := strings.TrimSpace(in.ToDate); s != "" {
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			return DailyStatsQuery{}, fmt.Errorf("invalid to_date: %w", err)
		}
		to = t
	}
	if s := strings.TrimSpace(in.FromDate); s != "" {
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			return DailyStatsQuery{}, fmt.Errorf("invalid from_date: %w", err)
		}
		from = t
	}
	if from.After(to) {
		return DailyStatsQuery{}, fmt.Errorf("from_date must be on or before to_date")
	}
	return DailyStatsQuery{FromDate: from, ToDate: to}, nil
}

func ToPBOrder(m OrderReadModel) *pb.OrderReadModel {
	out := &pb.OrderReadModel{
		OrderId:       m.OrderID,
		UserId:        m.UserID,
		Amount:        m.Amount,
		Status:        m.Status,
		PaymentId:     m.PaymentID,
		CreatedAtUnix: m.CreatedAt.Unix(),
	}
	if m.PaidAt != nil {
		out.PaidAtUnix = m.PaidAt.Unix()
	}
	return out
}
