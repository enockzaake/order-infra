package queue

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	exchangeOrders     = "orders"
	queueOrderCreated  = "order.created"
	queueOrderPaid     = "order.paid"
	queueOrderShipped  = "order.shipped"
	queuePaymentFailed = "payment.failed"
)

type RabbitMQPublisher struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewRabbitMQPublisher(url string) (*RabbitMQPublisher, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	if err := ch.ExchangeDeclare(exchangeOrders, "topic", true, false, false, false, nil); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	for _, q := range []string{queueOrderCreated, queueOrderPaid, queueOrderShipped, queuePaymentFailed} {
		if _, err := ch.QueueDeclare(q, true, false, false, false, nil); err != nil {
			ch.Close()
			conn.Close()
			return nil, err
		}
		if err := ch.QueueBind(q, q, exchangeOrders, false, nil); err != nil {
			ch.Close()
			conn.Close()
			return nil, err
		}
	}

	return &RabbitMQPublisher{conn: conn, ch: ch}, nil
}

func (p *RabbitMQPublisher) publish(ctx context.Context, routingKey string, payload []byte) error {
	return p.ch.PublishWithContext(ctx, exchangeOrders, routingKey, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        payload,
	})
}

func (p *RabbitMQPublisher) PublishOrderCreated(ctx context.Context, orderID string, payload []byte) error {
	return p.publish(ctx, queueOrderCreated, payload)
}

func (p *RabbitMQPublisher) PublishOrderPaid(ctx context.Context, orderID string, payload []byte) error {
	return p.publish(ctx, queueOrderPaid, payload)
}

func (p *RabbitMQPublisher) PublishOrderShipped(ctx context.Context, orderID string, payload []byte) error {
	return p.publish(ctx, queueOrderShipped, payload)
}

func (p *RabbitMQPublisher) PublishPaymentFailed(ctx context.Context, orderID string, payload []byte) error {
	return p.publish(ctx, queuePaymentFailed, payload)
}

func (p *RabbitMQPublisher) Close() error {
	if p.ch != nil {
		p.ch.Close()
	}
	if p.conn != nil {
		return p.conn.Close()
	}
	return nil
}
