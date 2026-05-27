package order

import (
	"context"
	"log/slog"
	"time"
)

func StartPaymentTimeoutCompensator(ctx context.Context, svc *Service, logger *slog.Logger) {
	if logger == nil {
		logger = slog.Default()
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			n, err := svc.CompensatePaymentTimeout(ctx, 15*time.Minute, 200)
			if err != nil {
				logger.Warn("payment timeout compensator failed", "error", err)
			} else if n > 0 {
				logger.Info("payment timeout compensated", "count", n)
			}
			retried, err := svc.RetryCompensationTasks(ctx, 200)
			if err != nil {
				logger.Warn("payment compensation retry failed", "error", err)
				continue
			}
			if retried > 0 {
				logger.Info("payment compensation retried", "count", retried)
			}
		}
	}
}
