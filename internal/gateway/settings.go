package gateway

import (
	"context"
	"sync"

	"minimall-lab/internal/kit"
)

type RuntimeSettings struct {
	mu sync.RWMutex
	kit.GatewayConfig
}

func NewRuntimeSettings(cfg kit.GatewayConfig) *RuntimeSettings {
	if cfg.RateLimitPerSecond <= 0 {
		cfg.RateLimitPerSecond = 50
	}
	return &RuntimeSettings{GatewayConfig: cfg}
}

func (s *RuntimeSettings) Apply(cfg kit.GatewayConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cfg.RateLimitPerSecond > 0 {
		s.RateLimitPerSecond = cfg.RateLimitPerSecond
	}
	if cfg.JWTSecret != "" {
		s.JWTSecret = cfg.JWTSecret
	}
	if cfg.AdminAPIKey != "" {
		s.AdminAPIKey = cfg.AdminAPIKey
	}
	if cfg.AdminUsername != "" {
		s.AdminUsername = cfg.AdminUsername
	}
	if cfg.AdminPassword != "" {
		s.AdminPassword = cfg.AdminPassword
	}
	s.JWTEnabled = cfg.JWTEnabled
}

func (s *RuntimeSettings) Snapshot() kit.GatewayConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.GatewayConfig
}

func WatchGatewayConfig(ctx context.Context, discovery *kit.EtcdDiscovery, key string, settings *RuntimeSettings) {
	if discovery == nil || key == "" {
		return
	}
	kit.WatchJSONConfig[kit.GatewayConfig](ctx, discovery.Client(), key, settings.Apply)
}
