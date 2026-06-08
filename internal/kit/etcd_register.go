package kit

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

const (
	registrationRetryMin = time.Second
	registrationRetryMax = 30 * time.Second
)

// Register blocks until the service key is written with a live lease, then keeps
// renewing in the background. Lease loss triggers automatic re-registration until
// ctx is canceled.
func (d *EtcdDiscovery) Register(ctx context.Context, name, address string) error {
	if d == nil || d.client == nil {
		return nil
	}

	d.regMu.Lock()
	if d.regCancel != nil {
		d.regMu.Unlock()
		return fmt.Errorf("etcd: registration already running")
	}
	regCtx, cancel := context.WithCancel(ctx)
	d.regCancel = cancel
	d.regMu.Unlock()

	firstOK := make(chan struct{})
	go func() {
		_ = d.runRegistrationLoop(regCtx, name, address, firstOK)
	}()

	waitCtx, waitCancel := context.WithTimeout(ctx, 45*time.Second)
	defer waitCancel()

	select {
	case <-firstOK:
		return nil
	case <-waitCtx.Done():
		d.stopRegistration()
		return fmt.Errorf("etcd: registration timeout: %w", waitCtx.Err())
	}
}

func (d *EtcdDiscovery) runRegistrationLoop(ctx context.Context, name, address string, firstOK chan struct{}) error {
	backoff := registrationRetryMin
	var once sync.Once

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		sessionCtx, sessionCancel := context.WithCancel(ctx)
		registered := make(chan struct{})
		done := make(chan bool, 1)

		go func() {
			done <- d.runRegistrationSession(sessionCtx, name, address, registered)
		}()

		select {
		case <-ctx.Done():
			sessionCancel()
			<-done
			return ctx.Err()
		case <-registered:
			once.Do(func() { close(firstOK) })
		case <-done:
			sessionCancel()
			continue
		}

		select {
		case <-ctx.Done():
			sessionCancel()
			<-done
			return ctx.Err()
		case leaseLost := <-done:
			sessionCancel()
			if leaseLost {
				slog.Warn("etcd lease lost, re-registering",
					"service", name, "address", address)
			}
		}

		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		backoff = minDuration(backoff*2, registrationRetryMax)
	}
}

// runRegistrationSession blocks until keepalive ends. Returns true if the lease was lost.
func (d *EtcdDiscovery) runRegistrationSession(
	ctx context.Context,
	name, address string,
	registered chan struct{},
) bool {
	lease, err := d.client.Grant(ctx, d.ttl)
	if err != nil {
		slog.Debug("etcd grant failed", "error", err)
		return false
	}

	key := fmt.Sprintf("%s/%s/%s", d.prefix, name, strings.ReplaceAll(address, "/", "_"))
	if _, err := d.client.Put(ctx, key, address, clientv3.WithLease(lease.ID)); err != nil {
		slog.Debug("etcd put failed", "key", key, "error", err)
		return false
	}

	d.regMu.Lock()
	d.leaseID = lease.ID
	d.regKey = key
	d.regMu.Unlock()

	keepAliveCh, err := d.client.KeepAlive(ctx, lease.ID)
	if err != nil {
		slog.Debug("etcd keepalive start failed", "error", err)
		return false
	}

	close(registered)

	for {
		select {
		case <-ctx.Done():
			return false
		case ka, ok := <-keepAliveCh:
			if !ok {
				slog.Error("etcd keepalive channel closed; lease invalid",
					"leaseID", lease.ID, "configuredTTL", d.ttl)
				return true
			}
			if ka != nil {
				slog.Debug("etcd keepalive", "leaseID", lease.ID, "ttl", ka.TTL)
			}
		}
	}
}

func (d *EtcdDiscovery) stopRegistration() {
	d.regMu.Lock()
	cancel := d.regCancel
	leaseID := d.leaseID
	key := d.regKey
	d.regCancel = nil
	d.leaseID = 0
	d.regKey = ""
	d.regMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if d.client == nil || leaseID == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := d.client.Revoke(ctx, leaseID); err != nil {
		slog.Debug("etcd revoke lease", "leaseID", leaseID, "error", err)
	}
	if key != "" {
		if _, err := d.client.Delete(ctx, key); err != nil {
			slog.Debug("etcd delete registration key", "key", key, "error", err)
		}
	}
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
