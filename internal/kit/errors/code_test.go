package errors

import (
	"testing"
)

func TestCodeError(t *testing.T) {
	err := NewCodeError(40001, "insufficient stock")
	if err.Code() != 40001 {
		t.Errorf("expected code 40001, got %d", err.Code())
	}
	if err.Msg() != "insufficient stock" {
		t.Errorf("expected msg 'insufficient stock', got %s", err.Msg())
	}
	if err.Detail() != "" {
		t.Errorf("expected empty detail, got %s", err.Detail())
	}
}

func TestCodeErrorWithDetail(t *testing.T) {
	err := ErrInsufficientStock.WithDetail("product=p1 need=5 have=3")
	if err.Detail() != "product=p1 need=5 have=3" {
		t.Errorf("unexpected detail: %s", err.Detail())
	}
	if !contains(err.Error(), "insufficient stock") {
		t.Errorf("error message should contain base msg")
	}
}

func TestCodeErrorWrap(t *testing.T) {
	err := ErrUserNotFound.Wrap("user not found", "userID", "u1")
	if err.Code() != 10001 {
		t.Errorf("expected code 10001, got %d", err.Code())
	}
	if !contains(err.Detail(), "userID=u1") {
		t.Errorf("detail should contain userID=u1, got %s", err.Detail())
	}
}

func TestWrap(t *testing.T) {
	orig := NewCodeError(500, "original")
	wrapped := Wrap(orig, 999, "fallback")
	if wrapped.Code() != 500 {
		t.Errorf("should preserve original code, got %d", wrapped.Code())
	}

	plain := NewCodeError(123, "plain error")
	wrappedPlain := Wrap(plain, 999, "fallback")
	if wrappedPlain.Code() != 123 {
		t.Errorf("should preserve original code, got %d", wrappedPlain.Code())
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchSubstring(s, sub)
}

func searchSubstring(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
