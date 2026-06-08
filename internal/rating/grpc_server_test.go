package rating

import (
	"context"
	"strings"
	"testing"
)

func TestRatingGRPC_NilRequestsReturnBadRequest(t *testing.T) {
	s := NewGRPCServer(nil)
	cases := []struct {
		name string
		call func() error
	}{
		{"create_rating", func() error { _, err := s.CreateRating(context.Background(), nil); return err }},
		{"get_rating", func() error { _, err := s.GetRating(context.Background(), nil); return err }},
		{"create_reply", func() error { _, err := s.CreateRatingReply(context.Background(), nil); return err }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if err == nil || !strings.Contains(err.Error(), "[90002]") {
				t.Fatalf("expected bad request error, got %v", err)
			}
		})
	}
}

func TestRatingGRPC_InvalidQueriesReturnBadRequest(t *testing.T) {
	s := NewGRPCServer(nil)
	_, err := s.ListProductRatings(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "[90002]") {
		t.Fatalf("expected bad request for empty product_id, got %v", err)
	}
	_, err = s.ListRatingReplies(context.Background(), nil)
	if err == nil || !strings.Contains(err.Error(), "[90002]") {
		t.Fatalf("expected bad request for empty rating_id, got %v", err)
	}
}
