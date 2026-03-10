package repository

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/storage/rabbitmq"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
)

type ConfirmationRepository struct {
	mq *rabbitmq.Rabbitmq
	cq *amqp.Queue
}

func NewConfirmationRepository(mq *rabbitmq.Rabbitmq) (*ConfirmationRepository, error) {
	cq, err := mq.DeclareQueue("confirmation_queue")
	if err != nil {
		return nil, err
	}
	return &ConfirmationRepository{mq: mq, cq: cq}, nil
}

func (cr *ConfirmationRepository) SendConfirmationEmail(ctx context.Context, email, confirmationLink string) error {
	msg := domain.ConfirmationMessage{
		Email:            email,
		ConfirmationLink: confirmationLink,
	}
	return cr.mq.Publish(ctx, cr.cq, msg)
}
