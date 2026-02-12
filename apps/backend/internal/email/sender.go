package email

import "context"

type Sender interface {
	SendOrderConfirmation(ctx context.Context, to string, orderID string) error
	SendShippingUpdate(ctx context.Context, to string, orderID string, status string) error
	SendPaymentFailed(ctx context.Context, to string, orderID string) error
}
