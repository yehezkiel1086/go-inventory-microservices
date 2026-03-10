package repository

import (
	"context"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/adapter/storage/postgres"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/domain"
)

type ProductRepository struct {
	db *postgres.DB
}

func NewProductRepository(db *postgres.DB) *ProductRepository {
	return &ProductRepository{db}
}

func toResponse(p *domain.Product) *domain.ProductResponse {
	return &domain.ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		CreatedAt:   p.CreatedAt.String(),
		UpdatedAt:   p.UpdatedAt.String(),
	}
}

func (r *ProductRepository) CreateProduct(ctx context.Context, product *domain.Product) (*domain.ProductResponse, error) {
	if err := r.db.GetDB().WithContext(ctx).Create(product).Error; err != nil {
		return nil, err
	}
	return toResponse(product), nil
}

func (r *ProductRepository) GetProductByID(ctx context.Context, id uint) (*domain.Product, error) {
	var product domain.Product
	if err := r.db.GetDB().WithContext(ctx).First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *ProductRepository) ListProducts(ctx context.Context) ([]domain.ProductResponse, error) {
	var products []domain.Product
	if err := r.db.GetDB().WithContext(ctx).Find(&products).Error; err != nil {
		return nil, err
	}

	responses := make([]domain.ProductResponse, len(products))
	for i, p := range products {
		responses[i] = *toResponse(&p)
	}
	return responses, nil
}

func (r *ProductRepository) UpdateProduct(ctx context.Context, product *domain.Product) (*domain.ProductResponse, error) {
	if err := r.db.GetDB().WithContext(ctx).Save(product).Error; err != nil {
		return nil, err
	}
	return toResponse(product), nil
}

func (r *ProductRepository) DeleteProduct(ctx context.Context, id uint) error {
	return r.db.GetDB().WithContext(ctx).Delete(&domain.Product{}, id).Error
}
