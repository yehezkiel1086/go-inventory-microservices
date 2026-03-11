package domain

import "gorm.io/gorm"

type OrderStatus string
type PaymentMethod string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusCancelled OrderStatus = "cancelled"

	PaymentMethodCreditCard   PaymentMethod = "credit_card"
	PaymentMethodDebitCard    PaymentMethod = "debit_card"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
)

type Order struct {
	gorm.Model
	UserID        uint          `json:"user_id"        gorm:"not null;index"`
	Status        OrderStatus   `json:"status"         gorm:"type:varchar(20);not null;default:'pending'"`
	TotalAmount   float64       `json:"total_amount"   gorm:"not null"`
	PaymentMethod PaymentMethod `json:"payment_method" gorm:"type:varchar(30);not null"`
	PaymentID     *uint64       `json:"payment_id"     gorm:"index"`
	Items         []OrderItem   `json:"items"          gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE"`
}

type OrderItem struct {
	gorm.Model
	OrderID   uint    `json:"order_id"   gorm:"not null;index"`
	ProductID uint    `json:"product_id" gorm:"not null"`
	Name      string  `json:"name"       gorm:"size:255;not null"`
	Price     float64 `json:"price"      gorm:"not null"`
	Quantity  int32   `json:"quantity"   gorm:"not null"`
	Subtotal  float64 `json:"subtotal"   gorm:"not null"`
}

// DTO types

type CreateOrderItemRequest struct {
	ProductID uint  `json:"product_id" binding:"required"`
	Quantity  int32 `json:"quantity"   binding:"required,gt=0"`
}

type CreateOrderRequest struct {
	PaymentMethod PaymentMethod            `json:"payment_method" binding:"required"`
	Items         []CreateOrderItemRequest `json:"items"      binding:"required,min=1,dive"`
}

type OrderItemResponse struct {
	ID        uint    `json:"id"`
	ProductID uint    `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Quantity  int32   `json:"quantity"`
	Subtotal  float64 `json:"subtotal"`
}

type OrderResponse struct {
	ID            uint                `json:"id"`
	UserID        uint                `json:"user_id"`
	Status        OrderStatus         `json:"status"`
	TotalAmount   float64             `json:"total_amount"`
	PaymentMethod PaymentMethod       `json:"payment_method"`
	PaymentID     *uint64             `json:"payment_id,omitempty"`
	Items         []OrderItemResponse `json:"items"`
	CreatedAt     string              `json:"created_at"`
	UpdatedAt     string              `json:"updated_at"`
}

// ProductInfo is fetched from product-service during order creation
type ProductInfo struct {
	ID    uint
	Name  string
	Price float64
	Stock int32
}
