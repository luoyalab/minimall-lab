package kit

import (
	"context"
	"log/slog"
	"sync/atomic"

	"go.etcd.io/etcd/client/v3"
)

// AtomicConfig holds hot-reloaded config with lock-free readers (atomic.Pointer).
// Writers call Store from WatchJSONConfig; readers call Load or Snapshot per request.
type AtomicConfig[T any] struct {
	ptr atomic.Pointer[T]
}

// NewAtomicConfig returns a config holder with an initial snapshot.
func NewAtomicConfig[T any](initial T) *AtomicConfig[T] {
	a := &AtomicConfig[T]{}
	a.Store(initial)
	return a
}

// Store replaces the entire config snapshot atomically.
func (a *AtomicConfig[T]) Store(v T) {
	p := new(T)
	*p = v
	a.ptr.Store(p)
}

// Load returns a copy of the current config (safe for concurrent readers).
func (a *AtomicConfig[T]) Load() T {
	p := a.ptr.Load()
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// WatchJSON wires etcd JSON watch to Store. normalize runs before each store (optional).
func (a *AtomicConfig[T]) WatchJSON(ctx context.Context, cli *clientv3.Client, key string, normalize func(T) T) {
	if cli == nil || key == "" {
		return
	}
	WatchJSONConfig(ctx, cli, key, func(cfg T) {
		if normalize != nil {
			cfg = normalize(cfg)
		}
		a.Store(cfg)
		slog.Info("config hot-reloaded from etcd", "key", key)
	})
}
