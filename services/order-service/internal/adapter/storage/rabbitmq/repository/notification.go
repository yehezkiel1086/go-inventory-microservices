package repository

import (
	"context"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/storage/rabbitmq"
)

type orderNotificationMessage struct {
	Email       string  `json:"email"`
	OrderID     uint    `json:"order_id"`
	TotalAmount float64 `json:"total_amount"`
	Message     string  `json:"message"`
}

type NotificationRepository struct {
	mq *rabbitmq.Rabbitmq
	nq *amqp.Queue
}

// SendNotification implements [port.NotificationRepository].
func (nr *NotificationRepository) SendNotification(ctx context.Context, email string, orderID uint, totalAmount float64) error {
	panic("unimplemented")
}

func NewNotificationRepository(mq *rabbitmq.Rabbitmq) (*NotificationRepository, error) {
	nq, err := mq.DeclareQueue("notification_queue")
	if err != nil {
		return nil, err
	}
	return &NotificationRepository{mq: mq, nq: nq}, nil
}

func (nr *NotificationRepository) SendOrderConfirmation(ctx context.Context, email string, orderID uint, totalAmount float64) error {
	msg := orderNotificationMessage{
		Email:       email,
		OrderID:     orderID,
		TotalAmount: totalAmount,
		Message:     fmt.Sprintf("Your order #%d has been confirmed. Total: $%.2f", orderID, totalAmount),
	}
	return nr.mq.Publish(ctx, nr.nq, msg)
}
