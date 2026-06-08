package user

import (
	"context"
	"log/slog"
	"strings"

	"minimall-lab/internal/kit/errors"
)

// SeedDemoUser ensures the default demo account exists (dev / lab convenience).
func SeedDemoUser(ctx context.Context, svc *Service) {
	if svc == nil {
		return
	}
	_, err := svc.Register(ctx, "demo", "demo123", "演示用户")
	if err == nil {
		slog.Info("seeded demo user", "username", "demo")
		return
	}
	if ce, ok := err.(errors.CodeError); ok && ce.Code() == errors.ErrConflictErr.Code() {
		return
	}
	if strings.Contains(strings.ToLower(err.Error()), "already exists") {
		return
	}
	slog.Warn("seed demo user skipped", "error", err)
}
