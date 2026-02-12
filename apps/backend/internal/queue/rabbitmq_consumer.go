package queue

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"

	"infra/internal/domain"
	"infra/internal/email"
	"infra/internal/logger"
)

type EmailWorker struct {
	conn    *amqp.Connection
	ch      *amqp.Channel
	emailer email.Sender
	log     *logger.Logger
}

func NewEmailWorker(url string, emailer email.Sender, log *logger.Logger) (*EmailWorker, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	if err := ch.Qos(1, 0, false); err != nil {
		ch.Close()
		conn.Close()
		return nil, err
	}

	return &EmailWorker{conn: conn, ch: ch, emailer: emailer, log: log}, nil
}

func (w *EmailWorker) Run(ctx context.Context) {
	go w.consumeOrderCreated(ctx)
	go w.consumePaymentFailed(ctx)
}


func (w *EmailWorker) Close() error {
	if w.ch != nil {
		w.ch.Close()
	}
	if w.conn != nil {
		return w.conn.Close()
	}
	return nil
}

func (w *EmailWorker) consumeOrderCreated(ctx context.Context) {
	msgs, err := w.ch.ConsumeWithContext(ctx, queueOrderCreated, "email-worker-created", false, false, false, false, nil)
	if err != nil {
		w.log.Error("failed to consume order.created", map[string]any{"error": err.Error()})
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			w.handleOrderCreated(d)
		}
	}
}

func (w *EmailWorker) handleOrderCreated(d amqp.Delivery) {
	var evt domain.OrderEvent
	if err := json.Unmarshal(d.Body, &evt); err != nil {
		w.log.Error("invalid order.created payload", map[string]any{"error": err.Error()})
		d.Nack(false, false)
		return
	}

	emailTo := ""
	if evt.Order != nil {
		emailTo = evt.Order.CustomerEmail
	}
	if emailTo == "" {
		w.log.Warn("order.created missing customer_email", map[string]any{"order_id": evt.OrderID})
		d.Ack(false)
		return
	}

	if err := w.emailer.SendOrderConfirmation(context.Background(), emailTo, evt.OrderID); err != nil {
		w.log.Error("failed to send order confirmation", map[string]any{"order_id": evt.OrderID, "error": err.Error()})
		d.Nack(false, true)
		return
	}
	d.Ack(false)
}

func (w *EmailWorker) consumePaymentFailed(ctx context.Context) {
	msgs, err := w.ch.ConsumeWithContext(ctx, queuePaymentFailed, "email-worker-payment-failed", false, false, false, false, nil)
	if err != nil {
		w.log.Error("failed to consume payment.failed", map[string]any{"error": err.Error()})
		return
	}

	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			w.handlePaymentFailed(d)
		}
	}
}

func (w *EmailWorker) handlePaymentFailed(d amqp.Delivery) {
	var evt domain.OrderEvent
	if err := json.Unmarshal(d.Body, &evt); err != nil {
		w.log.Error("invalid payment.failed payload", map[string]any{"error": err.Error()})
		d.Nack(false, false)
		return
	}

	emailTo := evt.CustomerEmail
	if emailTo == "" && evt.Order != nil {
		emailTo = evt.Order.CustomerEmail
	}
	if emailTo == "" {
		w.log.Warn("payment.failed missing customer_email", map[string]any{"order_id": evt.OrderID})
		d.Ack(false)
		return
	}

	if err := w.emailer.SendPaymentFailed(context.Background(), emailTo, evt.OrderID); err != nil {
		w.log.Error("failed to send payment failed email", map[string]any{"order_id": evt.OrderID, "error": err.Error()})
		d.Nack(false, true)
		return
	}
	d.Ack(false)
}
