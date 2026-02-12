package email

import (
	"context"

	"infra/internal/logger"
)

type LogSender struct {
	log *logger.Logger
}

func NewLogSender(log *logger.Logger) *LogSender {
	return &LogSender{log: log}
}

func (s *LogSender) SendOrderConfirmation(ctx context.Context, to string, orderID string) error {
	s.log.Info("email: order confirmation", map[string]any{"to": to, "order_id": orderID})
	return nil
}

func (s *LogSender) SendShippingUpdate(ctx context.Context, to string, orderID string, status string) error {
	s.log.Info("email: shipping update", map[string]any{"to": to, "order_id": orderID, "status": status})
	return nil
}

func (s *LogSender) SendPaymentFailed(ctx context.Context, to string, orderID string) error {
	s.log.Info("email: payment failed", map[string]any{"to": to, "order_id": orderID})
	return nil
}
