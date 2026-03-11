package client

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/yehezkiel1086/go-grpc-inventory-microservices/services/common/genproto/payment/protobuf"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/core/domain"
)

type PaymentClient struct {
	client pb.PaymentServiceClient
	conn   *grpc.ClientConn
}

func NewPaymentClient(conf *config.PaymentService) (*PaymentClient, error) {
	addr := fmt.Sprintf("%s:%s", conf.Host, conf.Port)
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to payment-service at %s: %w", addr, err)
	}
	return &PaymentClient{client: pb.NewPaymentServiceClient(conn), conn: conn}, nil
}

func (c *PaymentClient) Close() error {
	return c.conn.Close()
}

func (c *PaymentClient) ProcessPayment(ctx context.Context, orderID uint, amount float64, method domain.PaymentMethod) (uint64, error) {
	var pbMethod pb.PaymentMethod
	switch method {
	case domain.PaymentMethodCreditCard:
		pbMethod = pb.PaymentMethod_CREDIT_CARD
	case domain.PaymentMethodDebitCard:
		pbMethod = pb.PaymentMethod_DEBIT_CARD
	case domain.PaymentMethodBankTransfer:
		pbMethod = pb.PaymentMethod_BANK_TRANSFER
	default:
		pbMethod = pb.PaymentMethod_PAYMENT_METHOD_UNSPECIFIED
	}

	res, err := c.client.ProcessPayment(ctx, &pb.ProcessPaymentRequest{
		OrderId:       uint64(orderID),
		Amount:        amount,
		PaymentMethod: pbMethod,
	})
	if err != nil {
		return 0, err
	}

	if res.Status != pb.PaymentStatus_SUCCESS {
		return 0, fmt.Errorf("payment unsuccessful with status: %s", res.Status)
	}

	return res.PaymentId, nil
}

func (c *PaymentClient) RefundPayment(ctx context.Context, paymentID uint64) error {
	res, err := c.client.RefundPayment(ctx, &pb.RefundPaymentRequest{PaymentId: paymentID})
	if err != nil {
		return err
	}
	if !res.Success {
		return fmt.Errorf("refund unsuccessful for payment %d", paymentID)
	}
	return nil
}
