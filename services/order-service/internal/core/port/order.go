package port

import (
	"context"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/core/domain"
)

type OrderRepository interface {
	CreateOrder(ctx context.Context, order *domain.Order) (*domain.OrderResponse, error)
	GetOrderByID(ctx context.Context, id uint) (*domain.Order, error)
	GetOrdersByUserID(ctx context.Context, userID uint) ([]domain.OrderResponse, error)
	UpdateOrderStatus(ctx context.Context, id uint, status domain.OrderStatus) error
	SetPaymentID(ctx context.Context, id uint, paymentID uint64) error
}

type OrderService interface {
	CreateOrder(ctx context.Context, userID uint, req *domain.CreateOrderRequest) (*domain.OrderResponse, error)
	GetOrder(ctx context.Context, userID, orderID uint) (*domain.OrderResponse, error)
	GetUserOrders(ctx context.Context, userID uint) ([]domain.OrderResponse, error)
	CancelOrder(ctx context.Context, userID, orderID uint) error
}

type ProductClient interface {
	GetProduct(ctx context.Context, id uint) (*domain.ProductInfo, error)
	DeductStock(ctx context.Context, id uint, quantity int32) error
}

type PaymentClient interface {
	ProcessPayment(ctx context.Context, orderID uint, amount float64, method domain.PaymentMethod) (uint64, error)
	RefundPayment(ctx context.Context, paymentID uint64) error
}
