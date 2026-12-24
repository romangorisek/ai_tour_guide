package mail

import (
	"context"
	"log/slog"
)

// Log is the dev sender when there is no SMTP server: it only logs the email,
// so links in it can be opened from the log. The end-to-end tests read
// Verification Links from there.
type Log struct {
	Logger *slog.Logger
}

func (l Log) Send(_ context.Context, m Message) error {
	l.Logger.Info("email logged, not sent: no SMTP_URL", "to", m.To, "subject", m.Subject, "body", m.Body)
	return nil
}
