package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/product-service/internal/core/domain"
)

const (
	productKeyPrefix = "product:"
	productListKey   = "product:list"
	cacheTTL         = 5 * time.Minute
)

type ProductCacheRepository struct {
	client *redis.Client
}

func NewProductCacheRepository(client *redis.Client) *ProductCacheRepository {
	return &ProductCacheRepository{client}
}

func productKey(id uint) string {
	return fmt.Sprintf("%s%d", productKeyPrefix, id)
}

func (c *ProductCacheRepository) GetProduct(ctx context.Context, id uint) (*domain.ProductResponse, error) {
	val, err := c.client.Get(ctx, productKey(id)).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil // cache miss — not an error
	}
	if err != nil {
		return nil, err
	}

	var product domain.ProductResponse
	if err := json.Unmarshal([]byte(val), &product); err != nil {
		return nil, err
	}
	return &product, nil
}

func (c *ProductCacheRepository) SetProduct(ctx context.Context, product *domain.ProductResponse) error {
	data, err := json.Marshal(product)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, productKey(product.ID), data, cacheTTL).Err()
}

func (c *ProductCacheRepository) DeleteProduct(ctx context.Context, id uint) error {
	return c.client.Del(ctx, productKey(id)).Err()
}

func (c *ProductCacheRepository) GetList(ctx context.Context) ([]domain.ProductResponse, error) {
	val, err := c.client.Get(ctx, productListKey).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil // cache miss
	}
	if err != nil {
		return nil, err
	}

	var products []domain.ProductResponse
	if err := json.Unmarshal([]byte(val), &products); err != nil {
		return nil, err
	}
	return products, nil
}

func (c *ProductCacheRepository) SetList(ctx context.Context, products []domain.ProductResponse) error {
	data, err := json.Marshal(products)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, productListKey, data, cacheTTL).Err()
}

func (c *ProductCacheRepository) DeleteListCache(ctx context.Context) error {
	return c.client.Del(ctx, productListKey).Err()
}
