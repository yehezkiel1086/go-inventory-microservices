package port

import (
	"context"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
)

type ProductClient interface {
	CreateProduct(ctx context.Context, req *domain.CreateProductRequest) (*domain.ProductResponse, error)
	GetProduct(ctx context.Context, id uint) (*domain.ProductResponse, error)
	ListProducts(ctx context.Context) ([]domain.ProductResponse, error)
	UpdateProduct(ctx context.Context, id uint, req *domain.UpdateProductRequest) (*domain.ProductResponse, error)
	DeleteProduct(ctx context.Context, id uint) error
}
