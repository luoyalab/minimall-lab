package product

import "testing"

func TestDisplayName(t *testing.T) {
	if got := displayName("iPhone", "128G"); got != "iPhone (128G)" {
		t.Fatalf("got %q", got)
	}
	if got := displayName("iPhone", ""); got != "iPhone" {
		t.Fatalf("got %q", got)
	}
	if got := displayName("", "128G"); got != " (128G)" {
		t.Fatalf("got %q", got)
	}
}

