package client

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/common/genproto/product/protobuf"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/core/domain"
)

type ProductClient struct {
	client pb.ProductServiceClient
	conn   *grpc.ClientConn
}

func NewProductClient(conf *config.ProductService) (*ProductClient, error) {
	addr := fmt.Sprintf("%s:%s", conf.Host, conf.Port)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to product-service at %s: %w", addr, err)
	}
	return &ProductClient{client: pb.NewProductServiceClient(conn), conn: conn}, nil
}

func (c *ProductClient) Close() error {
	return c.conn.Close()
}

func (c *ProductClient) GetProduct(ctx context.Context, id uint) (*domain.ProductInfo, error) {
	res, err := c.client.GetProduct(ctx, &pb.GetProductRequest{Id: uint64(id)})
	if err != nil {
		return nil, err
	}
	return &domain.ProductInfo{
		ID:    uint(res.Id),
		Name:  res.Name,
		Price: res.Price,
		Stock: res.Stock,
	}, nil
}

func (c *ProductClient) DeductStock(ctx context.Context, id uint, quantity int32) error {
	_, err := c.client.DeductStock(ctx, &pb.DeductStockRequest{
		Id:       uint64(id),
		Quantity: quantity,
	})
	return err
}
