package main

import (
	"log/slog"
	"os"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/adapter/handler"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/adapter/storage/rabbitmq"
	smtpAdapter "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/adapter/storage/smtp"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/core/service"
)

func handleError(err error, msg string) {
	if err != nil {
		slog.Error(msg, "error", err)
		os.Exit(1)
	}
}

func main() {
	conf, err := config.New()
	handleError(err, "failed to load .env configs")
	slog.Info(".env configs loaded", "service", "notification-service")

	mq, err := rabbitmq.New(conf.Rabbitmq)
	handleError(err, "failed to connect to rabbitmq")
	slog.Info("rabbitmq connected successfully")
	defer mq.CloseChan()
	defer mq.CloseConn()

	notifQueue, err := mq.DeclareQueue("notification_queue")
	handleError(err, "failed to declare notification queue")

	confirmQueue, err := mq.DeclareQueue("confirmation_queue")
	handleError(err, "failed to declare confirmation queue")

	slog.Info("queues declared", "queues", []string{"notification_queue", "confirmation_queue"})

	notifMsgs, err := mq.Consume(notifQueue)
	handleError(err, "failed to consume notification queue")

	confirmMsgs, err := mq.Consume(confirmQueue)
	handleError(err, "failed to consume confirmation queue")

	smtpClient := smtpAdapter.New(conf.SMTP)
	notifSvc := service.NewNotificationService(smtpClient)
	notifHandler := handler.NewNotificationHandler(notifSvc)

	slog.Info("waiting for messages on both queues")

	// consume notification_queue in background
	go notifHandler.ListenNotifications(notifMsgs)

	// block on confirmation_queue in main goroutine
	notifHandler.ListenConfirmations(confirmMsgs)
}
