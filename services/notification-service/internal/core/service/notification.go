package service

import (
	"context"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/adapter/storage/smtp"
)

type NotificationService struct {
	smtp *smtp.SMTPClient
}

func NewNotificationService(smtp *smtp.SMTPClient) *NotificationService {
	return &NotificationService{smtp: smtp}
}

func (ns *NotificationService) SendEmail(_ context.Context, to, message string) error {
	return ns.smtp.SendEmail(to, "Welcome!", message)
}
