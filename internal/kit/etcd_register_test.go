package kit

import (
	"testing"
	"time"
)

func TestMinDuration(t *testing.T) {
	if got := minDuration(2*time.Second, 5*time.Second); got != 2*time.Second {
		t.Fatalf("got %v", got)
	}
	if got := minDuration(10*time.Second, 5*time.Second); got != 5*time.Second {
		t.Fatalf("got %v", got)
	}
}
