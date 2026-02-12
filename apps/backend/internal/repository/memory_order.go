package repository

import (
	"context"
	"sync"

	"infra/internal/domain"
)

type MemoryOrderRepo struct {
	mu     sync.RWMutex
	orders map[string]*domain.Order
}

func NewMemoryOrderRepo() *MemoryOrderRepo {
	return &MemoryOrderRepo{orders: make(map[string]*domain.Order)}
}

func (r *MemoryOrderRepo) Create(ctx context.Context, order *domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Deep copy items
	items := make([]domain.OrderItem, len(order.Items))
	copy(items, order.Items)

	r.orders[order.ID] = &domain.Order{
		ID:            order.ID,
		CustomerEmail: order.CustomerEmail,
		Status:        order.Status,
		ShippingAddr:  order.ShippingAddr,
		Items:         items,
		TotalCents:    order.TotalCents,
		PaymentID:     order.PaymentID,
		CreatedAt:     order.CreatedAt,
		UpdatedAt:     order.UpdatedAt,
	}
	return nil
}

func (r *MemoryOrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	o, ok := r.orders[id]
	if !ok {
		return nil, ErrNotFound
	}

	// Return a copy
	items := make([]domain.OrderItem, len(o.Items))
	copy(items, o.Items)
	return &domain.Order{
		ID:            o.ID,
		CustomerEmail: o.CustomerEmail,
		Status:        o.Status,
		ShippingAddr:  o.ShippingAddr,
		Items:         items,
		TotalCents:    o.TotalCents,
		PaymentID:     o.PaymentID,
		CreatedAt:     o.CreatedAt,
		UpdatedAt:     o.UpdatedAt,
	}, nil
}

func (r *MemoryOrderRepo) UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	o, ok := r.orders[id]
	if !ok {
		return ErrNotFound
	}
	o.Status = status
	return nil
}

func (r *MemoryOrderRepo) UpdatePayment(ctx context.Context, id string, paymentID string, status domain.OrderStatus) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	o, ok := r.orders[id]
	if !ok {
		return ErrNotFound
	}
	o.PaymentID = paymentID
	o.Status = status
	return nil
}
