package queue

import "context"

type EventPublisher interface {
	PublishOrderCreated(ctx context.Context, orderID string, payload []byte) error
	PublishOrderPaid(ctx context.Context, orderID string, payload []byte) error
	PublishOrderShipped(ctx context.Context, orderID string, payload []byte) error
	PublishPaymentFailed(ctx context.Context, orderID string, payload []byte) error
	Close() error
}
