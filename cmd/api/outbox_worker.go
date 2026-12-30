package main

import (
	"context"
	"time"
)

func (app *application) runOutboxWorker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			app.logger.Info("outbox worker stopped")
			return

		case <-ticker.C:
			app.processOutbox()
		}
	}
}
