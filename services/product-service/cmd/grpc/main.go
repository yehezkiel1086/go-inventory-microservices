package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/common/genproto/product/protobuf"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/adapter/handler"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/adapter/storage/postgres"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/adapter/storage/postgres/repository"
	redisdb "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/adapter/storage/redis"
	cacheRepository "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/adapter/storage/redis/repository"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/service"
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

	err = db.Migrate(&domain.Product{})
	handleError(err, "failed to migrate product schema")
	slog.Info("product schema migrated")

	// redis
	redisClient, err := redisdb.New(ctx, conf.Redis)
	handleError(err, "failed to connect to redis")
	slog.Info("redis connected", "host", conf.Redis.Host)

	// dependency injection
	productRepo := repository.NewProductRepository(db)
	productCache := cacheRepository.NewProductCacheRepository(redisClient)
	productSvc := service.NewProductService(productRepo, productCache)
	productHandler := handler.NewProductHandler(productSvc)

	// gRPC server
	addr := fmt.Sprintf("%s:%s", conf.GRPC.Host, conf.GRPC.Port)
	lis, err := net.Listen("tcp", addr)
	handleError(err, "failed to listen on "+addr)

	grpcServer := grpc.NewServer()
	pb.RegisterProductServiceServer(grpcServer, productHandler)

	// enable reflection for grpcurl / Postman during development
	reflection.Register(grpcServer)

	slog.Info("product-service gRPC server starting", "addr", addr)
	if err := grpcServer.Serve(lis); err != nil {
		handleError(err, "gRPC server failed")
	}
}
