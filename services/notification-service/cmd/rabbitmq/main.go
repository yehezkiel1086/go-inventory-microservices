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

	q, err := mq.DeclareQueue("notification_queue")
	handleError(err, "failed to declare notification queue")
	slog.Info("notification queue declared successfully")

	msgs, err := mq.Consume(q)
	handleError(err, "failed to register consumer")
	slog.Info("consumer registered, waiting for messages")

	// wire dependencies
	smtpClient := smtpAdapter.New(conf.SMTP)
	notifSvc := service.NewNotificationService(smtpClient)
	notifHandler := handler.NewNotificationHandler(notifSvc)

	// block — Listen exits when the channel is closed
	notifHandler.Listen(msgs)
}
