package events

import (
	"strings"
	"testing"

	"minimall-lab/internal/kit"
)

func TestMessaging_RequiresClient(t *testing.T) {
	_, _, err := Messaging(nil, kit.NATSConfig{})
	if err == nil || !strings.Contains(err.Error(), "nats client is required") {
		t.Fatalf("expected nil-client error, got %v", err)
	}
}

func TestSubscriber_WrapsMessagingError(t *testing.T) {
	_, err := Subscriber(nil, kit.NATSConfig{})
	if err == nil || !strings.Contains(err.Error(), "event subscriber") {
		t.Fatalf("expected wrapped subscriber error, got %v", err)
	}
}

