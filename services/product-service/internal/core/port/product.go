package port

import (
	"context"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/domain"
)

type ProductRepository interface {
	CreateProduct(ctx context.Context, product *domain.Product) (*domain.ProductResponse, error)
	GetProductByID(ctx context.Context, id uint) (*domain.Product, error)
	ListProducts(ctx context.Context) ([]domain.ProductResponse, error)
	UpdateProduct(ctx context.Context, product *domain.Product) (*domain.ProductResponse, error)
	DeleteProduct(ctx context.Context, id uint) error
}

type ProductCacheRepository interface {
	GetProduct(ctx context.Context, id uint) (*domain.ProductResponse, error)
	SetProduct(ctx context.Context, product *domain.ProductResponse) error
	DeleteProduct(ctx context.Context, id uint) error
	DeleteListCache(ctx context.Context) error
	GetList(ctx context.Context) ([]domain.ProductResponse, error)
	SetList(ctx context.Context, products []domain.ProductResponse) error
}

type ProductService interface {
	CreateProduct(ctx context.Context, req *domain.CreateProductRequest) (*domain.ProductResponse, error)
	GetProduct(ctx context.Context, id uint) (*domain.ProductResponse, error)
	ListProducts(ctx context.Context) ([]domain.ProductResponse, error)
	UpdateProduct(ctx context.Context, id uint, req *domain.UpdateProductRequest) (*domain.ProductResponse, error)
	DeleteProduct(ctx context.Context, id uint) error
	DeductStock(ctx context.Context, id uint, quantity int32) (*domain.ProductResponse, error)
}
