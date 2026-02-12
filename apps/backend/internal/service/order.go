package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"infra/internal/domain"
	"infra/internal/queue"
	"infra/internal/repository"
)

type OrderService struct {
	repo   repository.OrderRepository
	pub    queue.EventPublisher
	logger queue.EventLogger
}

func NewOrderService(repo repository.OrderRepository, pub queue.EventPublisher, logger queue.EventLogger) *OrderService {
	return &OrderService{repo: repo, pub: pub, logger: logger}
}

func (s *OrderService) CreateOrder(ctx context.Context, req domain.CreateOrderRequest) (*domain.Order, error) {
	if len(req.Items) == 0 {
		return nil, ErrInvalidOrder
	}

	var total int64
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, ErrInvalidOrder
		}
		total += int64(item.Quantity) * item.UnitPriceCents
	}

	now := time.Now()
	order := &domain.Order{
		ID:            uuid.New().String(),
		CustomerEmail: req.CustomerEmail,
		Status:        domain.OrderStatusPending,
		ShippingAddr:  req.ShippingAddr,
		Items:         req.Items,
		TotalCents:    total,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.repo.Create(ctx, order); err != nil {
		return nil, err
	}

	// Publish to RabbitMQ for worker (emails, inventory, etc.)
	payload, _ := json.Marshal(domain.OrderEvent{
		EventType: domain.EventOrderCreated,
		OrderID:   order.ID,
		Order:     order,
		Timestamp: now.UTC().Format(time.RFC3339),
	})
	if err := s.pub.PublishOrderCreated(ctx, order.ID, payload); err != nil {
		// Log but don't fail - order is created
	}

	// Log to Kafka for analytics (future)
	_ = s.logger.LogEvent(ctx, domain.EventOrderCreated, payload)

	return order, nil
}

func (s *OrderService) GetOrder(ctx context.Context, id string) (*domain.Order, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *OrderService) HandlePaymentWebhook(ctx context.Context, payload domain.PaymentWebhookPayload) error {
	order, err := s.repo.GetByID(ctx, payload.OrderID)
	if err != nil {
		return err
	}

	if payload.Status == "succeeded" {
		if err := s.repo.UpdatePayment(ctx, payload.OrderID, payload.PaymentID, domain.OrderStatusPaid); err != nil {
			return err
		}
		evt, _ := json.Marshal(domain.OrderEvent{
			EventType: domain.EventOrderPaid,
			OrderID:   payload.OrderID,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
		_ = s.pub.PublishOrderPaid(ctx, payload.OrderID, evt)
		_ = s.logger.LogEvent(ctx, domain.EventOrderPaid, evt)
		return nil
	}

	// Payment failed - publish to RabbitMQ for worker to send email
	if err := s.repo.UpdateStatus(ctx, payload.OrderID, domain.OrderStatusFailed); err != nil {
		return err
	}
	evt, _ := json.Marshal(domain.OrderEvent{
		EventType:     domain.EventPaymentFailed,
		OrderID:       payload.OrderID,
		CustomerEmail: order.CustomerEmail,
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
	})
	_ = s.pub.PublishPaymentFailed(ctx, payload.OrderID, evt)
	_ = s.logger.LogEvent(ctx, domain.EventPaymentFailed, evt)
	return nil
}
