package scheduler

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"

	"bankapi/internal/service"
)

type creditScheduler interface {
}

func StartCreditScheduler(credits *service.CreditService, logger *logrus.Logger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		logger.Info("credit scheduler tick")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		_ = credits.ProcessOverdue(ctx)
		cancel()
	}
}
