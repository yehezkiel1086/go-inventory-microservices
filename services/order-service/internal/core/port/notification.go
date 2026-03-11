package port

import "context"

type NotificationRepository interface {
	SendOrderConfirmation(ctx context.Context, email string, orderID uint, totalAmount float64) error
	SendNotification(ctx context.Context, email string, orderID uint, totalAmount float64) error
}
