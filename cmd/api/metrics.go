package main

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

type notificationMetrics struct {
	attempts atomic.Int64
	retries  atomic.Int64
	sent     atomic.Int64
	failed   atomic.Int64
}

func (app *application) metricsHandler(w http.ResponseWriter, r *http.Request) {
	metrics := map[string]int64{
		"notification_attempts": app.metrics.attempts.Load(),
		"notification_retries":  app.metrics.retries.Load(),
		"notifications_sent":    app.metrics.sent.Load(),
		"notifications_failed":  app.metrics.failed.Load(),
		"notifications_pending": int64(len(app.outbox.Pending())),
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(metrics); err != nil {
		app.logger.Error("failed to encode metrics", "error", err)
	}
}
