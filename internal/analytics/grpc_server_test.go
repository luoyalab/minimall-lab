package analytics

import (
	"strings"
	"testing"
)

func TestMapQueryError_WrapsBadRequestCode(t *testing.T) {
	err := mapQueryError(assertErr("invalid query"))
	if err == nil {
		t.Fatal("expected wrapped error")
	}
	if !strings.Contains(err.Error(), "[90002]") {
		t.Fatalf("expected bad request code in error, got %v", err)
	}
}

type assertErr string

func (e assertErr) Error() string { return string(e) }
