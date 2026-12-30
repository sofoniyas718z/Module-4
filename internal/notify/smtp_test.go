package notify

import (
	"context"
	"testing"
)

func TestSMTPNotifierSend(t *testing.T) {
	renderer, err := NewTemplateRenderer()
	if err != nil {
		t.Fatal(err)
	}

	notifier := SMTPNotifier{
		Addr:     "localhost:1025",
		From:     "no-reply@addiseats.local",
		Renderer: renderer,
	}

	notification := Notification{
		To: Recipient{
			Email: "customer@example.com",
		},
		Template: "order_confirmed",
		Data: map[string]any{
			"OrderID": "order-123",
			"Area":    "Bole",
			"Total":   522.50,
		},
	}

	err = notifier.Send(context.Background(), notification)
	if err != nil {
		t.Fatalf("failed to send email: %v", err)
	}
}
