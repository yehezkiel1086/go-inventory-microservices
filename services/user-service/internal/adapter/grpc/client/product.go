package client

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/common/genproto/product/protobuf"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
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

	return &ProductClient{
		client: pb.NewProductServiceClient(conn),
		conn:   conn,
	}, nil
}

func (pc *ProductClient) Close() error {
	return pc.conn.Close()
}

func (pc *ProductClient) CreateProduct(ctx context.Context, req *domain.CreateProductRequest) (*domain.ProductResponse, error) {
	res, err := pc.client.CreateProduct(ctx, &pb.CreateProductRequest{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	})
	if err != nil {
		return nil, err
	}
	return protoToProduct(res), nil
}

func (pc *ProductClient) GetProduct(ctx context.Context, id uint) (*domain.ProductResponse, error) {
	res, err := pc.client.GetProduct(ctx, &pb.GetProductRequest{Id: uint64(id)})
	if err != nil {
		return nil, err
	}
	return protoToProduct(res), nil
}

func (pc *ProductClient) ListProducts(ctx context.Context) ([]domain.ProductResponse, error) {
	res, err := pc.client.ListProducts(ctx, &pb.ListProductsRequest{})
	if err != nil {
		return nil, err
	}

	products := make([]domain.ProductResponse, len(res.Products))
	for i, p := range res.Products {
		products[i] = *protoToProduct(p)
	}
	return products, nil
}

func (pc *ProductClient) UpdateProduct(ctx context.Context, id uint, req *domain.UpdateProductRequest) (*domain.ProductResponse, error) {
	res, err := pc.client.UpdateProduct(ctx, &pb.UpdateProductRequest{
		Id:          uint64(id),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	})
	if err != nil {
		return nil, err
	}
	return protoToProduct(res), nil
}

func (pc *ProductClient) DeleteProduct(ctx context.Context, id uint) error {
	_, err := pc.client.DeleteProduct(ctx, &pb.DeleteProductRequest{Id: uint64(id)})
	return err
}

// protoToProduct maps the generated protobuf response to the shared domain type
func protoToProduct(p *pb.ProductResponse) *domain.ProductResponse {
	return &domain.ProductResponse{
		ID:          uint(p.Id),
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
