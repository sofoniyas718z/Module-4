package notify

import "testing"

func TestMemoryOutbox(t *testing.T) {
	outbox := NewMemoryOutbox()

	notification := Notification{
		Template: "order.created",
		Data: map[string]any{
			"order_id": "order-123",
		},
	}

	if err := outbox.Add(notification); err != nil {
		t.Fatal(err)
	}

	pending := outbox.Pending()

	if len(pending) != 1 {
		t.Fatalf("expected 1 pending notification, got %d", len(pending))
	}

	if pending[0].Notification.Template != "order.created" {
		t.Fatal("incorrect notification stored")
	}

	if err := outbox.MarkSent(pending[0].ID); err != nil {
		t.Fatal(err)
	}

	pending = outbox.Pending()

	if len(pending) != 0 {
		t.Fatalf("expected 0 pending notifications, got %d", len(pending))
	}
}

func TestMarkSentMissingNotification(t *testing.T) {
	outbox := NewMemoryOutbox()

	err := outbox.MarkSent("missing-id")

	if err != ErrOutboxItemNotFound {
		t.Fatal("expected ErrOutboxItemNotFound")
	}
}
