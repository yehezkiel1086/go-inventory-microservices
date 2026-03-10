package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/handler"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/storage/postgres"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/storage/postgres/repository"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/storage/rabbitmq"
	rabbitmqRepository "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/storage/rabbitmq/repository"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/service"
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
	slog.Info(".env configs loaded successfully", "app", conf.App.Name, "env", conf.App.Env)

	ctx := context.Background()

	db, err := postgres.New(ctx, conf.DB)
	handleError(err, "unable to connect to postgres db")
	slog.Info("postgres db connection established successfully", "db", conf.DB.Name)

	err = db.Migrate(&domain.User{})
	handleError(err, "failed to migrate dbs")
	slog.Info("db migrations successful")

	mq, err := rabbitmq.New(conf.Rabbitmq)
	handleError(err, "failed to establish connection with rabbitmq")
	slog.Info("rabbitmq connected successfully")
	defer mq.CloseChan()
	defer mq.CloseConn()

	notifRepo, err := rabbitmqRepository.NewNotificationRepository(mq)
	handleError(err, "failed to declare notification queue")
	slog.Info("notification queue declared successfully")

	confirmRepo, err := rabbitmqRepository.NewConfirmationRepository(mq)
	handleError(err, "failed to declare confirmation queue")
	slog.Info("confirmation queue declared successfully")

	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(conf.JWT, conf.HTTP, userRepo, notifRepo, confirmRepo)
	userHandler := handler.NewUserHandler(userSvc)

	authSvc := service.NewAuthService(conf.JWT, userRepo)
	authHandler := handler.NewAuthHandler(conf.JWT, authSvc)

	r := handler.NewRouter(conf.HTTP, conf.JWT, userHandler, authHandler)

	err = r.Serve(conf.HTTP)
	handleError(err, "failed to serve user service")
}
