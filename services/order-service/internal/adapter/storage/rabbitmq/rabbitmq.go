package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/config"
)

type Rabbitmq struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func New(conf *config.Rabbitmq) (*Rabbitmq, error) {
	uri := fmt.Sprintf("amqp://%s:%s@%s:%s/", conf.User, conf.Password, conf.Host, conf.Port)
	conn, err := amqp.Dial(uri)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &Rabbitmq{conn: conn, ch: ch}, nil
}

func (r *Rabbitmq) DeclareQueue(name string) (*amqp.Queue, error) {
	q, err := r.ch.QueueDeclare(name, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func (r *Rabbitmq) Publish(ctx context.Context, q *amqp.Queue, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}
	return r.ch.PublishWithContext(ctx, "", q.Name, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
}

func (r *Rabbitmq) CloseChan() error { return r.ch.Close() }
func (r *Rabbitmq) CloseConn() error { return r.conn.Close() }
