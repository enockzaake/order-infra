package repository

import (
	"context"

	"infra/internal/domain"
)

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id string) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error
	UpdatePayment(ctx context.Context, id string, paymentID string, status domain.OrderStatus) error
}
