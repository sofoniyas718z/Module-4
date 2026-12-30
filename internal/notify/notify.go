package notify

import (
	"context"
	"log"
)

type Recipient struct {
	Email string
	Phone string
}

type Notification struct {
	To       Recipient
	Template string
	Data     map[string]any
}

type Notifier interface {
	Send(ctx context.Context, n Notification) error
}

type LogNotifier struct{}

func (l LogNotifier) Send(ctx context.Context, n Notification) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	log.Printf("notification sent: template=%s", n.Template)

	return nil
}
