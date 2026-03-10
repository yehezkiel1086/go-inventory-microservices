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

func (nh *NotificationHandler) ListenNotifications(msgs <-chan amqp.Delivery) {
	for d := range msgs {
		var msg domain.NotificationMessage
		if err := json.Unmarshal(d.Body, &msg); err != nil {
			slog.Error("failed to unmarshal notification message", "error", err)
			d.Nack(false, false)
			continue
		}

		if err := nh.svc.SendEmail(context.Background(), msg.Email, "Welcome!", msg.Message); err != nil {
			slog.Error("failed to send notification email", "email", msg.Email, "error", err)
			d.Nack(false, true)
			continue
		}

		slog.Info("notification email sent", "email", msg.Email)
		d.Ack(false)
	}
}

func (nh *NotificationHandler) ListenConfirmations(msgs <-chan amqp.Delivery) {
	for d := range msgs {
		var msg domain.ConfirmationMessage
		if err := json.Unmarshal(d.Body, &msg); err != nil {
			slog.Error("failed to unmarshal confirmation message", "error", err)
			d.Nack(false, false)
			continue
		}

		body := "Please confirm your email by clicking the link below:\n\n" + msg.ConfirmationLink
		if err := nh.svc.SendEmail(context.Background(), msg.Email, "Confirm your email", body); err != nil {
			slog.Error("failed to send confirmation email", "email", msg.Email, "error", err)
			d.Nack(false, true)
			continue
		}

		slog.Info("confirmation email sent", "email", msg.Email)
		d.Ack(false)
	}
}
