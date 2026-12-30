package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sofoniyas718z/Module-4/internal/menu"
	"github.com/sofoniyas718z/Module-4/internal/notify"
	"github.com/sofoniyas718z/Module-4/internal/order"
	"github.com/sofoniyas718z/Module-4/internal/user"
)

type failingNotifier struct {
	called       bool
	notification notify.Notification
}

func (f *failingNotifier) Send(ctx context.Context, n notify.Notification) error {
	f.called = true
	f.notification = n

	return errors.New("notification service unavailable")
}

func TestCreateOrderNotificationFailure(t *testing.T) {
	dishStore := menu.NewMemoryStore()
	users := user.NewMemoryStore()

	if err := user.SeedUsers(users); err != nil {
		t.Fatal(err)
	}

	notifier := &failingNotifier{}

	app := &application{
		logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
		dishes:        dishStore,
		orders:        order.NewMemoryStore(),
		users:         users,
		notifier:      notifier,
		outbox:        notify.NewMemoryOutbox(),
		notifications: make(map[string]struct{}),
	}

	body := strings.NewReader(`{
		"area": "Bole",
		"dish_ids": ["d1"]
	}`)

	req := httptest.NewRequest(http.MethodPost, "/v1/orders", body)

	ctx := context.WithValue(req.Context(), userIDKey, "user-1")
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	app.createOrder(rec, req)
	app.wg.Wait()

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if !notifier.called {
		t.Fatal("expected notifier to be called")
	}

	if notifier.notification.Template != "order.created" {
		t.Errorf("unexpected notification template: %s", notifier.notification.Template)
	}
}
