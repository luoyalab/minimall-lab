package analytics

import (
	"testing"

	pb "minimall-protocol/gen/go/pb"
)

func TestNormalizeOrderQuery_Defaults(t *testing.T) {
	q, err := NormalizeOrderQuery(&pb.OrderQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if q.Page != 1 || q.PageSize != defaultPageSize {
		t.Fatalf("unexpected pagination: page=%d size=%d", q.Page, q.PageSize)
	}
	if q.SortBy != sortByCreatedAt || q.SortOrder != sortDesc {
		t.Fatalf("unexpected sort: %s %s", q.SortBy, q.SortOrder)
	}
}

func TestNormalizeOrderQuery_InvalidSort(t *testing.T) {
	_, err := NormalizeOrderQuery(&pb.OrderQuery{SortBy: "invalid"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNormalizeDailyStatsQuery_DefaultRange(t *testing.T) {
	q, err := NormalizeDailyStatsQuery(&pb.DailyStatsQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if q.ToDate.Before(q.FromDate) {
		t.Fatal("to before from")
	}
}
