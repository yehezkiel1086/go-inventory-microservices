package port

import "context"

type NotificationService interface {
	SendEmail(ctx context.Context, to, message string) error
}
