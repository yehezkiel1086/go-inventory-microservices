package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/core/domain"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/core/port"
)

type OrderService struct {
	orderRepo     port.OrderRepository
	productClient port.ProductClient
	paymentClient port.PaymentClient
	notifRepo     port.NotificationRepository
}

func NewOrderService(
	orderRepo port.OrderRepository,
	productClient port.ProductClient,
	paymentClient port.PaymentClient,
	notifRepo port.NotificationRepository,
) *OrderService {
	return &OrderService{
		orderRepo:     orderRepo,
		productClient: productClient,
		paymentClient: paymentClient,
		notifRepo:     notifRepo,
	}
}

func (s *OrderService) CreateOrder(ctx context.Context, userID uint, req *domain.CreateOrderRequest) (*domain.OrderResponse, error) {
	// 1. validate all products and build order items
	items := make([]domain.OrderItem, 0, len(req.Items))
	var totalAmount float64

	for _, reqItem := range req.Items {
		product, err := s.productClient.GetProduct(ctx, reqItem.ProductID)
		if err != nil {
			return nil, fmt.Errorf("product %d not found: %w", reqItem.ProductID, err)
		}

		if product.Stock < reqItem.Quantity {
			return nil, fmt.Errorf("insufficient stock for product %d: have %d, need %d",
				reqItem.ProductID, product.Stock, reqItem.Quantity)
		}

		subtotal := product.Price * float64(reqItem.Quantity)
		totalAmount += subtotal

		items = append(items, domain.OrderItem{
			ProductID: reqItem.ProductID,
			Name:      product.Name,
			Price:     product.Price,
			Quantity:  reqItem.Quantity,
			Subtotal:  subtotal,
		})
	}

	// 2. persist order in pending state
	order := &domain.Order{
		UserID:        userID,
		Status:        domain.OrderStatusPending,
		TotalAmount:   totalAmount,
		PaymentMethod: req.PaymentMethod,
		Items:         items,
	}

	res, err := s.orderRepo.CreateOrder(ctx, order)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// 3. process payment
	paymentID, err := s.paymentClient.ProcessPayment(ctx, order.ID, totalAmount, req.PaymentMethod)
	if err != nil {
		// payment failed — cancel the order
		if updateErr := s.orderRepo.UpdateOrderStatus(ctx, order.ID, domain.OrderStatusCancelled); updateErr != nil {
			slog.Error("failed to cancel order after payment failure", "order_id", order.ID, "error", updateErr)
		}
		return nil, fmt.Errorf("payment failed: %w", err)
	}

	// 4. persist payment id + confirm order
	if err := s.orderRepo.SetPaymentID(ctx, order.ID, paymentID); err != nil {
		slog.Error("failed to set payment id", "order_id", order.ID, "error", err)
	}

	if err := s.orderRepo.UpdateOrderStatus(ctx, order.ID, domain.OrderStatusConfirmed); err != nil {
		slog.Error("failed to confirm order", "order_id", order.ID, "error", err)
	}

	// 5. deduct stock for each item — best-effort, log failures
	for _, item := range items {
		if err := s.productClient.DeductStock(ctx, item.ProductID, item.Quantity); err != nil {
			slog.Error("failed to deduct stock", "product_id", item.ProductID, "quantity", item.Quantity, "error", err)
		}
	}

	// 6. refresh response with updated status + payment id
	updatedOrder, err := s.orderRepo.GetOrderByID(ctx, order.ID)
	if err != nil {
		return res, nil // return original response if refresh fails
	}

	finalRes := toOrderResponse(updatedOrder)

	// 7. send order confirmation notification — non-fatal
	// email is fetched from JWT claims in handler and passed via ctx value
	if email, ok := ctx.Value(orderEmailKey).(string); ok && email != "" {
		if err := s.notifRepo.SendNotification(ctx, email, order.ID, totalAmount); err != nil {
			slog.Warn("failed to send order confirmation", "order_id", order.ID, "error", err)
		}
	}

	return finalRes, nil
}

func (s *OrderService) GetOrder(ctx context.Context, userID, orderID uint) (*domain.OrderResponse, error) {
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	// ensure the order belongs to the requesting user
	if order.UserID != userID {
		return nil, fmt.Errorf("order not found")
	}

	return toOrderResponse(order), nil
}

func (s *OrderService) GetUserOrders(ctx context.Context, userID uint) ([]domain.OrderResponse, error) {
	return s.orderRepo.GetOrdersByUserID(ctx, userID)
}

func (s *OrderService) CancelOrder(ctx context.Context, userID, orderID uint) error {
	order, err := s.orderRepo.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}

	if order.UserID != userID {
		return fmt.Errorf("order not found")
	}

	if order.Status == domain.OrderStatusCancelled {
		return fmt.Errorf("order is already cancelled")
	}

	if order.Status == domain.OrderStatusConfirmed {
		// refund payment if already paid
		if order.PaymentID != nil {
			if err := s.paymentClient.RefundPayment(ctx, *order.PaymentID); err != nil {
				return fmt.Errorf("failed to refund payment: %w", err)
			}
		}
	}

	return s.orderRepo.UpdateOrderStatus(ctx, orderID, domain.OrderStatusCancelled)
}

// context key for passing email into service layer
type contextKey string

const orderEmailKey contextKey = "order_email"

func WithEmail(ctx context.Context, email string) context.Context {
	return context.WithValue(ctx, orderEmailKey, email)
}

func toOrderResponse(order *domain.Order) *domain.OrderResponse {
	items := make([]domain.OrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		items[i] = domain.OrderItemResponse{
			ID:        item.ID,
			ProductID: item.ProductID,
			Name:      item.Name,
			Price:     item.Price,
			Quantity:  item.Quantity,
			Subtotal:  item.Subtotal,
		}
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
