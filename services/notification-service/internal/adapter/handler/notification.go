package handler

import (
	"context"
	"encoding/json"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/core/port"
)

type NotificationHandler struct {
	svc port.NotificationService
}

func NewNotificationHandler(svc port.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// Listen blocks and processes messages from the queue until the channel is closed.
func (nh *NotificationHandler) Listen(msgs <-chan amqp.Delivery) {
	for d := range msgs {
		var msg domain.NotificationMessage
		if err := json.Unmarshal(d.Body, &msg); err != nil {
			slog.Error("failed to unmarshal notification message", "error", err, "body", string(d.Body))
			d.Nack(false, false) // dead-letter, don't requeue malformed messages
			continue
		}

		if err := nh.svc.SendEmail(context.Background(), msg.Email, msg.Message); err != nil {
			slog.Error("failed to send email", "email", msg.Email, "error", err)
			d.Nack(false, true) // requeue on transient failure
			continue
		}

		slog.Info("email notification sent", "email", msg.Email)
		d.Ack(false)
	}
}
