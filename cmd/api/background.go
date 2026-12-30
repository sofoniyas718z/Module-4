package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"net/textproto"
	"time"

	"github.com/sofoniyas718z/Module-4/internal/notify"
)

func (app *application) background(fn func()) {
	app.wg.Add(1)

	go func() {
		defer app.wg.Done()

		defer func() {
			if err := recover(); err != nil {
				app.logger.Error("background task panic", "error", err)
			}
		}()

		fn()
	}()
}

func (app *application) sendNotification(n notify.Notification) {
	userID, _ := n.Data["user_id"].(string)

	if userID != "" {
		u, ok := app.users.GetByID(userID)
		if !ok {
			app.logger.Warn("notification skipped: user not found", "user_id", userID)
			return
		}

		switch n.Template {
		case "order.created":
			if !u.Preferences.OrderUpdates {
				return
			}
		case "delivery.updated":
			if !u.Preferences.DeliveryUpdates {
				return
			}
		case "promotion":
			if !u.Preferences.Promotions {
				return
			}
		}
	}

	orderID, _ := n.Data["OrderID"].(string)

	if orderID == "" {
		orderID, _ = n.Data["order_id"].(string)
	}

	key := ""

	if orderID != "" {
		key = fmt.Sprintf("%s:%s", n.Template, orderID)

		app.notificationMu.Lock()

		if app.notifications == nil {
			app.notifications = make(map[string]struct{})
		}

		if _, exists := app.notifications[key]; exists {
			app.notificationMu.Unlock()
			return
		}

		app.notifications[key] = struct{}{}
		app.notificationMu.Unlock()
	}

	if err := app.outbox.Add(n); err != nil {
		if key != "" {
			app.notificationMu.Lock()
			delete(app.notifications, key)
			app.notificationMu.Unlock()
		}

		app.logger.Error("failed to add notification to outbox", "error", err)
		return
	}

	app.logger.Info("notification added to outbox", "template", n.Template)

	app.background(app.processOutbox)
}

func (app *application) processOutbox() {
	app.outboxMu.Lock()
	defer app.outboxMu.Unlock()

	for _, item := range app.outbox.Pending() {
		if err := app.sendWithRetry(item.Notification); err != nil {
			app.metrics.failed.Add(1)

			app.logger.Error(
				"failed to send outbox notification",
				"notification_id", item.ID,
				"error", err,
			)
			continue
		}

		if err := app.outbox.MarkSent(item.ID); err != nil {
			app.logger.Error(
				"failed to mark notification as sent",
				"notification_id", item.ID,
				"error", err,
			)
			continue
		}

		app.metrics.sent.Add(1)

		app.logger.Info(
			"notification sent",
			"notification_id", item.ID,
			"template", item.Notification.Template,
		)
	}
}

func (app *application) sendWithRetry(n notify.Notification) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error

	for attempt := 1; attempt <= 4; attempt++ {
		app.metrics.attempts.Add(1)

		err = app.notifier.Send(ctx, n)

		if err == nil {
			return nil
		}

		if !isTemporaryError(err) || attempt == 4 {
			return err
		}

		app.metrics.retries.Add(1)

		delay := time.Duration(1<<(attempt-1)) * time.Second
		jitter := time.Duration(rand.Int63n(int64(delay / 2)))

		timer := time.NewTimer(delay + jitter)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	return err
}

func isTemporaryError(err error) bool {
	var smtpErr *textproto.Error
	if errors.As(err, &smtpErr) {
		return smtpErr.Code >= 400 && smtpErr.Code < 500
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout() || netErr.Temporary()
	}

	return false
}
