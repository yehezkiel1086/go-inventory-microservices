package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/config"
	grpcClient "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/grpc/client"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/handler"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/storage/postgres"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/storage/postgres/repository"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/storage/rabbitmq"
	rabbitmqRepository "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/storage/rabbitmq/repository"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/core/service"
)

func handleError(err error, msg string) {
	if err != nil {
		slog.Error(msg, "error", err)
		os.Exit(1)
	}
}

func main() {
	conf, err := config.New()
	handleError(err, "failed to load configs")
	slog.Info("configs loaded", "app", conf.App.Name, "env", conf.App.Env)

	ctx := context.Background()

	// postgres
	db, err := postgres.New(ctx, conf.DB)
	handleError(err, "failed to connect to postgres")
	slog.Info("postgres connected", "db", conf.DB.Name)

	err = db.Migrate(&domain.Order{}, &domain.OrderItem{})
	handleError(err, "failed to migrate order schema")
	slog.Info("order schema migrated")

	// rabbitmq
	mq, err := rabbitmq.New(conf.Rabbitmq)
	handleError(err, "failed to connect to rabbitmq")
	slog.Info("rabbitmq connected")
	defer mq.CloseChan()
	defer mq.CloseConn()

	notifRepo, err := rabbitmqRepository.NewNotificationRepository(mq)
	handleError(err, "failed to declare notification queue")
	slog.Info("notification queue declared")

	// grpc clients
	productClient, err := grpcClient.NewProductClient(conf.ProductService)
	handleError(err, "failed to connect to product-service")
	slog.Info("product-service gRPC client connected")
	defer productClient.Close()

	paymentClient, err := grpcClient.NewPaymentClient(conf.PaymentService)
	handleError(err, "failed to connect to payment-service")
	slog.Info("payment-service gRPC client connected")
	defer paymentClient.Close()

	// dependency injection
	orderRepo := repository.NewOrderRepository(db)
	orderSvc := service.NewOrderService(orderRepo, productClient, paymentClient, notifRepo)
	orderHandler := handler.NewOrderHandler(orderSvc)

	// router
	r := handler.NewRouter(conf.HTTP, conf.JWT, orderHandler)

	err = r.Serve(conf.HTTP)
	handleError(err, "failed to serve order-service")
}
