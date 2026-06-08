package auth

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

type repoStub struct {
	users map[string]struct {
		nickname string
		hash     string
	}
	dup bool
}

func (r *repoStub) CreateAuthUser(ctx context.Context, userID, username, nickname, passwordHash string) error {
	if r.dup {
		return errors.New("Duplicate entry")
	}
	if r.users == nil {
		r.users = map[string]struct {
			nickname string
			hash     string
		}{}
	}
	r.users[username] = struct {
		nickname string
		hash     string
	}{nickname: nickname, hash: passwordHash}
	return nil
}

func (r *repoStub) GetAuthByUsername(ctx context.Context, username string) (string, string, string, error) {
	u, ok := r.users[username]
	if !ok {
		return "", "", "", sql.ErrNoRows
	}
	return "uid-1", u.nickname, u.hash, nil
}

type metricsStub struct{}

func (metricsStub) Record(op, result string) {}

func TestRegisterAndLoginSuccess(t *testing.T) {
	svc := New(&repoStub{}, metricsStub{}, func(err error) bool { return false })
	u, err := svc.Register(context.Background(), "alice", "secret", "Alice")
	if err != nil || u.Username != "alice" {
		t.Fatalf("register unexpected: user=%+v err=%v", u, err)
	}
	lu, err := svc.Login(context.Background(), "alice", "secret")
	if err != nil || lu.UserID == "" {
		t.Fatalf("login unexpected: user=%+v err=%v", lu, err)
	}
}

func TestRegisterDuplicate(t *testing.T) {
	svc := New(&repoStub{dup: true}, metricsStub{}, func(err error) bool { return true })
	_, err := svc.Register(context.Background(), "alice", "secret", "Alice")
	if err == nil {
		t.Fatal("expected duplicate error")
	}
}
