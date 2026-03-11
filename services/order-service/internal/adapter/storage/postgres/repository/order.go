package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/storage/postgres"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/core/domain"
)

type OrderRepository struct {
	db *postgres.DB
}

func NewOrderRepository(db *postgres.DB) *OrderRepository {
	return &OrderRepository{db}
}

func toItemResponse(item domain.OrderItem) domain.OrderItemResponse {
	return domain.OrderItemResponse{
		ID:        item.ID,
		ProductID: item.ProductID,
		Name:      item.Name,
		Price:     item.Price,
		Quantity:  item.Quantity,
		Subtotal:  item.Subtotal,
	}
}

func toOrderResponse(order *domain.Order) *domain.OrderResponse {
	items := make([]domain.OrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		items[i] = toItemResponse(item)
	}
	return &domain.OrderResponse{
		ID:            order.ID,
		UserID:        order.UserID,
		Status:        order.Status,
		TotalAmount:   order.TotalAmount,
		PaymentMethod: order.PaymentMethod,
		PaymentID:     order.PaymentID,
		Items:         items,
		CreatedAt:     order.CreatedAt.String(),
		UpdatedAt:     order.UpdatedAt.String(),
	}
}

func (r *OrderRepository) CreateOrder(ctx context.Context, order *domain.Order) (*domain.OrderResponse, error) {
	if err := r.db.GetDB().WithContext(ctx).Create(order).Error; err != nil {
		return nil, err
	}
	return toOrderResponse(order), nil
}

func (r *OrderRepository) GetOrderByID(ctx context.Context, id uint) (*domain.Order, error) {
	var order domain.Order
	if err := r.db.GetDB().WithContext(ctx).
		Preload("Items").
		First(&order, id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) GetOrdersByUserID(ctx context.Context, userID uint) ([]domain.OrderResponse, error) {
	var orders []domain.Order
	if err := r.db.GetDB().WithContext(ctx).
		Preload("Items").
		Where("user_id = ?", userID).
		Find(&orders).Error; err != nil {
		return nil, err
	}

	responses := make([]domain.OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = *toOrderResponse(&o)
	}
	return responses, nil
}

func (r *OrderRepository) UpdateOrderStatus(ctx context.Context, id uint, status domain.OrderStatus) error {
	return r.db.GetDB().WithContext(ctx).
		Model(&domain.Order{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *OrderRepository) SetPaymentID(ctx context.Context, id uint, paymentID uint64) error {
	return r.db.GetDB().WithContext(ctx).
		Model(&domain.Order{}).
		Where("id = ?", id).
		Update("payment_id", paymentID).Error
}

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
