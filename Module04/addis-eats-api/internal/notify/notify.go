package notify

import (
	"context"
	"log/slog"
)

type Recipient struct {
	UserID string
	Email  string
}

type Notification struct {
	To       Recipient
	Template string         // e.g. "order.confirmed"
	Data     map[string]any // pre-formatted display values (e.g. TotalETB)
}

// Notifier keeps email/SMS/push behind one seam.
type Notifier interface {
	Send(ctx context.Context, n Notification) error
}

// LogNotifier is used in tests so no test ever sends a real message.
type LogNotifier struct {
	logger *slog.Logger
}

func NewLogNotifier(logger *slog.Logger) *LogNotifier {
	return &LogNotifier{logger: logger}
}

func (l *LogNotifier) Send(ctx context.Context, n Notification) error {
	// Never log full email, phone, or rendered body (Day 60 redaction rule).
	l.logger.Info("notification sent",
		"template", n.Template,
		"user_id", n.To.UserID,
	)
	return nil
}
