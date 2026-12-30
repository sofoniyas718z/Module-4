package main

import (
	"context"
	"io"
	"log/slog"
	"net/textproto"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/sofoniyas718z/Module-4/internal/notify"
	"github.com/sofoniyas718z/Module-4/internal/user"
)

type temporaryTestError struct{}

func (e temporaryTestError) Error() string {
	return "temporary network error"
}

func (e temporaryTestError) Timeout() bool {
	return false
}

func (e temporaryTestError) Temporary() bool {
	return true
}

type retryTestNotifier struct {
	mu    sync.Mutex
	calls int
}

func (n *retryTestNotifier) Send(ctx context.Context, notification notify.Notification) error {
	n.mu.Lock()
	defer n.mu.Unlock()

	n.calls++

	if n.calls == 1 {
		return temporaryTestError{}
	}

	return nil
}

type permanentTestNotifier struct {
	calls int
}

func (n *permanentTestNotifier) Send(ctx context.Context, notification notify.Notification) error {
	n.calls++

	return &textproto.Error{
		Code: 550,
		Msg:  "mailbox unavailable",
	}
}

type countingNotifier struct {
	calls atomic.Int32
}

func (n *countingNotifier) Send(ctx context.Context, notification notify.Notification) error {
	n.calls.Add(1)
	return nil
}

func TestSendNotificationRetriesTemporaryError(t *testing.T) {
	notifier := &retryTestNotifier{}

	app := &application{
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		notifier: notifier,
		outbox:   notify.NewMemoryOutbox(),
	}

	app.sendNotification(notify.Notification{
		Template: "order.created",
	})

	app.wg.Wait()

	notifier.mu.Lock()
	defer notifier.mu.Unlock()

	if notifier.calls != 2 {
		t.Fatalf("expected 2 attempts, got %d", notifier.calls)
	}
}

func TestSendNotificationDoesNotRetryPermanentError(t *testing.T) {
	notifier := &permanentTestNotifier{}

	app := &application{
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		notifier: notifier,
		outbox:   notify.NewMemoryOutbox(),
	}

	app.sendNotification(notify.Notification{
		Template: "order.created",
	})

	app.wg.Wait()

	if notifier.calls != 1 {
		t.Fatalf("expected 1 attempt, got %d", notifier.calls)
	}
}

func TestSendNotificationPreventsDuplicates(t *testing.T) {
	notifier := &countingNotifier{}

	app := &application{
		logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		notifier:      notifier,
		outbox:        notify.NewMemoryOutbox(),
		notifications: make(map[string]struct{}),
	}

	notification := notify.Notification{
		Template: "order.created",
		Data: map[string]any{
			"order_id": "order-123",
		},
	}

	app.sendNotification(notification)
	app.sendNotification(notification)

	app.wg.Wait()

	if got := notifier.calls.Load(); got != 1 {
		t.Fatalf("expected 1 notification, got %d", got)
	}
}

func TestSendNotificationRespectsPreferences(t *testing.T) {
	tests := []struct {
		name        string
		template    string
		preferences user.NotificationPreferences
		wantCalls   int32
	}{
		{
			name:        "disabled order updates",
			template:    "order.created",
			preferences: user.NotificationPreferences{},
			wantCalls:   0,
		},
		{
			name:     "enabled order updates",
			template: "order.created",
			preferences: user.NotificationPreferences{
				OrderUpdates: true,
			},
			wantCalls: 1,
		},
		{
			name:     "disabled delivery updates",
			template: "delivery.updated",
			preferences: user.NotificationPreferences{
				OrderUpdates: true,
			},
			wantCalls: 0,
		},
		{
			name:     "disabled promotions",
			template: "promotion",
			preferences: user.NotificationPreferences{
				OrderUpdates:    true,
				DeliveryUpdates: true,
			},
			wantCalls: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notifier := &countingNotifier{}
			users := user.NewMemoryStore()

			users.Add(user.User{
				ID:          "user-1",
				Preferences: tt.preferences,
			})

			app := &application{
				logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
				notifier:      notifier,
				outbox:        notify.NewMemoryOutbox(),
				users:         users,
				notifications: make(map[string]struct{}),
			}

			app.sendNotification(notify.Notification{
				Template: tt.template,
				Data: map[string]any{
					"user_id":  "user-1",
					"order_id": "order-123",
				},
			})

			app.wg.Wait()

			if got := notifier.calls.Load(); got != tt.wantCalls {
				t.Fatalf("expected %d calls, got %d", tt.wantCalls, got)
			}
		})
	}
}
