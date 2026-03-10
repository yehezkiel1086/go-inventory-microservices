package port

import "context"

type NotificationService interface {
	SendEmail(ctx context.Context, to, subject, body string) error
}
