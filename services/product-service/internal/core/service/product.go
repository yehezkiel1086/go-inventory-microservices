package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/port"
)

type ProductService struct {
	repo  port.ProductRepository
	cache port.ProductCacheRepository
}

func NewProductService(repo port.ProductRepository, cache port.ProductCacheRepository) *ProductService {
	return &ProductService{repo: repo, cache: cache}
}

func (s *ProductService) CreateProduct(ctx context.Context, req *domain.CreateProductRequest) (*domain.ProductResponse, error) {
	product := &domain.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}

	res, err := s.repo.CreateProduct(ctx, product)
	if err != nil {
		return nil, err
	}

	// invalidate list cache on write
	if err := s.cache.DeleteListCache(ctx); err != nil {
		slog.Warn("failed to invalidate product list cache", "error", err)
	}

	return res, nil
}

func (s *ProductService) GetProduct(ctx context.Context, id uint) (*domain.ProductResponse, error) {
	// cache-aside: check cache first
	cached, err := s.cache.GetProduct(ctx, id)
	if err != nil {
		slog.Warn("cache get failed, falling back to db", "id", id, "error", err)
	}
	if cached != nil {
		return cached, nil
	}

	product, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	res := &domain.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		CreatedAt:   product.CreatedAt.String(),
		UpdatedAt:   product.UpdatedAt.String(),
	}

	if err := s.cache.SetProduct(ctx, res); err != nil {
		slog.Warn("failed to set product cache", "id", id, "error", err)
	}

	return res, nil
}

func (s *ProductService) ListProducts(ctx context.Context) ([]domain.ProductResponse, error) {
	// check list cache first
	cached, err := s.cache.GetList(ctx)
	if err != nil {
		slog.Warn("list cache get failed, falling back to db", "error", err)
	}
	if cached != nil {
		return cached, nil
	}

	products, err := s.repo.ListProducts(ctx)
	if err != nil {
		return nil, err
	}

	if err := s.cache.SetList(ctx, products); err != nil {
		slog.Warn("failed to set product list cache", "error", err)
	}

	return products, nil
}

func (s *ProductService) UpdateProduct(ctx context.Context, id uint, req *domain.UpdateProductRequest) (*domain.ProductResponse, error) {
	product, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// only update non-zero fields
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}

	res, err := s.repo.UpdateProduct(ctx, product)
	if err != nil {
		return nil, err
	}

	// invalidate both item and list cache on write
	if err := s.cache.DeleteProduct(ctx, id); err != nil {
		slog.Warn("failed to invalidate product cache", "id", id, "error", err)
	}
	if err := s.cache.DeleteListCache(ctx); err != nil {
		slog.Warn("failed to invalidate product list cache", "error", err)
	}

	return res, nil
}

func (s *ProductService) DeleteProduct(ctx context.Context, id uint) error {
	if err := s.repo.DeleteProduct(ctx, id); err != nil {
		return err
	}

	if err := s.cache.DeleteProduct(ctx, id); err != nil {
		slog.Warn("failed to invalidate product cache on delete", "id", id, "error", err)
	}
	if err := s.cache.DeleteListCache(ctx); err != nil {
		slog.Warn("failed to invalidate product list cache on delete", "error", err)
	}

	return nil
}

func (s *ProductService) DeductStock(ctx context.Context, id uint, quantity int32) (*domain.ProductResponse, error) {
	product, err := s.repo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if product.Stock < quantity {
		return nil, errors.New("insufficient stock")
	}

	product.Stock -= quantity

	res, err := s.repo.UpdateProduct(ctx, product)
	if err != nil {
		return nil, err
	}

	// invalidate cache after stock change
	if err := s.cache.DeleteProduct(ctx, id); err != nil {
		slog.Warn("failed to invalidate product cache after stock deduction", "id", id, "error", err)
	}
	if err := s.cache.DeleteListCache(ctx); err != nil {
		slog.Warn("failed to invalidate list cache after stock deduction", "error", err)
	}

	return res, nil
}
