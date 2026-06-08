package user

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func testMetrics() *Metrics {
	return NewMetrics(prometheus.NewRegistry(), "user-test")
}

type mockRepo struct {
	users map[string]struct {
		username string
		nickname string
		hash     string
	}
}

func newMockRepo() *mockRepo {
	return &mockRepo{users: map[string]struct {
		username string
		nickname string
		hash     string
	}{}}
}

func (m *mockRepo) Upsert(ctx context.Context, userID, nickname string) error { return nil }
func (m *mockRepo) Get(ctx context.Context, userID string) (string, error) {
	if u, ok := m.users[userID]; ok {
		return u.nickname, nil
	}
	return "", sql.ErrNoRows
}
func (m *mockRepo) CreateAuthUser(ctx context.Context, userID, username, nickname, passwordHash string) error {
	for _, u := range m.users {
		if u.username == username {
			return errors.New("Duplicate entry")
		}
	}
	m.users[userID] = struct {
		username string
		nickname string
		hash     string
	}{username, nickname, passwordHash}
	return nil
}
func (m *mockRepo) GetAuthByUsername(ctx context.Context, username string) (string, string, string, error) {
	for id, u := range m.users {
		if u.username == username {
			return id, u.nickname, u.hash, nil
		}
	}
	return "", "", "", sql.ErrNoRows
}
func (m *mockRepo) ListAddresses(ctx context.Context, userID string) ([]Address, error) {
	return nil, nil
}
func (m *mockRepo) CreateAddress(ctx context.Context, a Address, setDefault bool) error { return nil }
func (m *mockRepo) DeleteAddress(ctx context.Context, userID, addressID string) error  { return nil }
func (m *mockRepo) SetDefaultAddress(ctx context.Context, userID, addressID string) error {
	return nil
}
func (m *mockRepo) ListCartItems(ctx context.Context, userID string) ([]CartItem, error) {
	return nil, nil
}
func (m *mockRepo) UpsertCartItem(ctx context.Context, userID string, item CartItem) ([]CartItem, error) {
	return []CartItem{item}, nil
}
func (m *mockRepo) UpdateCartItemQty(ctx context.Context, userID, productID string, quantity int32) ([]CartItem, error) {
	return nil, nil
}
func (m *mockRepo) RemoveCartItem(ctx context.Context, userID, productID string) ([]CartItem, error) {
	return nil, nil
}
func (m *mockRepo) ClearCart(ctx context.Context, userID string) ([]CartItem, error) {
	return []CartItem{}, nil
}

func TestRegisterDuplicateUsername(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testMetrics())
	_, err := svc.Register(context.Background(), "alice", "pass123", "Alice")
	if err != nil {
		t.Fatalf("first register: %v", err)
	}
	_, err = svc.Register(context.Background(), "alice", "other", "Alice2")
	if err == nil {
		t.Fatal("expected duplicate username error")
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testMetrics())
	_, err := svc.Register(context.Background(), "bob", "secret", "Bob")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	_, err = svc.Login(context.Background(), "bob", "wrong")
	if err == nil {
		t.Fatal("expected login failure")
	}
}

func TestLoginSuccess(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testMetrics())
	_, err := svc.Register(context.Background(), "dana", "secret", "Dana")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	user, err := svc.Login(context.Background(), "dana", "secret")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if user.Username != "dana" || user.Nickname != "Dana" {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestAddCartItem(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testMetrics())
	user, err := svc.Register(context.Background(), "carl", "pass", "Carl")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	items, err := svc.AddCartItem(context.Background(), user.UserID, "prd_1", "Item", 100, 2)
	if err != nil {
		t.Fatalf("add cart: %v", err)
	}
	if len(items) != 1 || items[0].Quantity != 2 {
		t.Fatalf("unexpected cart items: %+v", items)
	}
}
