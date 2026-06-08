package profile

import (
	"context"
	"database/sql"
	"testing"
)

type repoStub struct {
	users map[string]string
}

func (r *repoStub) Upsert(ctx context.Context, userID, nickname string) error {
	if r.users == nil {
		r.users = map[string]string{}
	}
	r.users[userID] = nickname
	return nil
}
func (r *repoStub) Get(ctx context.Context, userID string) (string, error) {
	n, ok := r.users[userID]
	if !ok {
		return "", sql.ErrNoRows
	}
	return n, nil
}

type metricsStub struct{}

func (metricsStub) Record(op, result string) {}

func TestCreateGetEnsure(t *testing.T) {
	svc := New(&repoStub{}, metricsStub{})
	if _, err := svc.CreateUser(context.Background(), "u1", "Nick"); err != nil {
		t.Fatal(err)
	}
	u, err := svc.GetUser(context.Background(), "u1")
	if err != nil || u.Nickname != "Nick" {
		t.Fatalf("unexpected user=%+v err=%v", u, err)
	}
	if err := svc.EnsureUser(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
}
