package gateway

import (
	"context"

	"minimall-lab/internal/kit"
)

// RuntimeSettings is gateway runtime config (file bootstrap + optional etcd hot reload).
// Reads use atomic.Pointer — no mutex, no data race with WatchJSONConfig.
type RuntimeSettings struct {
	config kit.AtomicConfig[kit.GatewayConfig]
}

func NewRuntimeSettings(cfg kit.GatewayConfig) *RuntimeSettings {
	s := &RuntimeSettings{}
	s.config.Store(normalizeGatewayConfig(cfg))
	return s
}

// Snapshot implements middleware.SettingsProvider.
func (s *RuntimeSettings) Snapshot() kit.GatewayConfig {
	return s.config.Load()
}

// storeFromEtcd merges a partial or full etcd patch onto the current snapshot, then stores atomically.
func (s *RuntimeSettings) storeFromEtcd(patch kit.GatewayConfig) {
	next := normalizeGatewayConfig(mergeGatewayConfig(s.config.Load(), patch))
	s.config.Store(next)
}

func normalizeGatewayConfig(cfg kit.GatewayConfig) kit.GatewayConfig {
	if cfg.RateLimitPerSecond <= 0 {
		cfg.RateLimitPerSecond = 50
	}
	return cfg
}

// mergeGatewayConfig overlays non-zero / explicit fields from patch onto base (etcd partial updates).
func mergeGatewayConfig(base, patch kit.GatewayConfig) kit.GatewayConfig {
	out := base
	if patch.RateLimitPerSecond > 0 {
		out.RateLimitPerSecond = patch.RateLimitPerSecond
	}
	if patch.JWTSecret != "" {
		out.JWTSecret = patch.JWTSecret
	}
	if patch.AdminAPIKey != "" {
		out.AdminAPIKey = patch.AdminAPIKey
	}
	if patch.AdminUsername != "" {
		out.AdminUsername = patch.AdminUsername
	}
	if patch.AdminPassword != "" {
		out.AdminPassword = patch.AdminPassword
	}
	out.JWTEnabled = patch.JWTEnabled
	return out
}

// WatchGatewayConfig watches etcd and atomically updates runtime settings.
func WatchGatewayConfig(ctx context.Context, discovery *kit.EtcdDiscovery, key string, settings *RuntimeSettings) {
	if discovery == nil || key == "" || settings == nil {
		return
	}
	kit.WatchJSONConfig(ctx, discovery.Client(), key, settings.storeFromEtcd)
}
