package queue

import "context"

type NoopPublisher struct{}

func NewNoopPublisher() *NoopPublisher {
	return &NoopPublisher{}
}

func (p *NoopPublisher) PublishOrderCreated(ctx context.Context, orderID string, payload []byte) error {
	return nil
}

func (p *NoopPublisher) PublishOrderPaid(ctx context.Context, orderID string, payload []byte) error {
	return nil
}

func (p *NoopPublisher) PublishOrderShipped(ctx context.Context, orderID string, payload []byte) error {
	return nil
}

func (p *NoopPublisher) PublishPaymentFailed(ctx context.Context, orderID string, payload []byte) error {
	return nil
}

func (p *NoopPublisher) Close() error {
	return nil
}
