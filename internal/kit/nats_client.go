package kit

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

// NATSClient holds a shared NATS connection. Core NATS and JetStream are opt-in per service.
type NATSClient struct {
	conn *nats.Conn
}

func NewNATSClient(cfg NATSConfig) (*NATSClient, error) {
	if cfg.URL == "" {
		return nil, fmt.Errorf("nats url is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var nc *nats.Conn
	var err error
	for {
		nc, err = nats.Connect(cfg.URL,
			nats.Name("minimall-lab"),
			nats.Timeout(3*time.Second),
			nats.RetryOnFailedConnect(true),
			nats.MaxReconnects(30),
			nats.ReconnectWait(time.Second),
		)
		if err == nil {
			return &NATSClient{conn: nc}, nil
		}
		if ctx.Err() != nil {
			return nil, fmt.Errorf("nats: %w", ctx.Err())
		}
		time.Sleep(time.Second)
	}
}

func (c *NATSClient) Conn() *nats.Conn {
	if c == nil {
		return nil
	}
	return c.conn
}

func (c *NATSClient) JetStream() (nats.JetStreamContext, error) {
	if c == nil || c.conn == nil {
		return nil, fmt.Errorf("nats: connection is not initialized")
	}
	return c.conn.JetStream()
}

func (c *NATSClient) Close() {
	if c != nil && c.conn != nil {
		c.conn.Close()
	}
}

func (c *NATSClient) Ready() error {
	if c == nil || c.conn == nil {
		return fmt.Errorf("nats: connection is not initialized")
	}
	if !c.conn.IsConnected() {
		return fmt.Errorf("nats: connection is not ready")
	}
	return nil
}

// NATSMode returns "core" or "jetstream". Mode in config wins; JetStream bool is legacy fallback.
func NATSMode(cfg NATSConfig) string {
	switch cfg.Mode {
	case "core", "jetstream":
		return cfg.Mode
	}
	if cfg.JetStream {
		return "jetstream"
	}
	return "core"
}
