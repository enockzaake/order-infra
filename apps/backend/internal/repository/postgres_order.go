package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"infra/internal/domain"
)

var ErrNotFound = errors.New("order not found")

type PostgresOrderRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresOrderRepo(pool *pgxpool.Pool) *PostgresOrderRepo {
	return &PostgresOrderRepo{pool: pool}
}

func (r *PostgresOrderRepo) Create(ctx context.Context, order *domain.Order) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO orders (id, customer_email, status, shipping_line1, shipping_line2, shipping_city, shipping_state, shipping_postal_code, shipping_country, total_cents, payment_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`,
		order.ID, order.CustomerEmail, order.Status,
		order.ShippingAddr.Line1, order.ShippingAddr.Line2, order.ShippingAddr.City,
		order.ShippingAddr.State, order.ShippingAddr.PostalCode, order.ShippingAddr.Country,
		order.TotalCents, order.PaymentID, order.CreatedAt, order.UpdatedAt,
	)
	if err != nil {
		return err
	}

	for _, item := range order.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items (order_id, product_sku, quantity, unit_price_cents)
			VALUES ($1, $2, $3, $4)
		`, order.ID, item.ProductSKU, item.Quantity, item.UnitPriceCents)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *PostgresOrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	var o domain.Order
	var line2 *string
	err := r.pool.QueryRow(ctx, `
		SELECT id, customer_email, status, shipping_line1, shipping_line2, shipping_city, shipping_state, shipping_postal_code, shipping_country, total_cents, payment_id, created_at, updated_at
		FROM orders WHERE id = $1
	`, id).Scan(
		&o.ID, &o.CustomerEmail, &o.Status,
		&o.ShippingAddr.Line1, &line2, &o.ShippingAddr.City,
		&o.ShippingAddr.State, &o.ShippingAddr.PostalCode, &o.ShippingAddr.Country,
		&o.TotalCents, &o.PaymentID, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if line2 != nil {
		o.ShippingAddr.Line2 = *line2
	}

	rows, err := r.pool.Query(ctx, `SELECT product_sku, quantity, unit_price_cents FROM order_items WHERE order_id = $1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item domain.OrderItem
		if err := rows.Scan(&item.ProductSKU, &item.Quantity, &item.UnitPriceCents); err != nil {
			return nil, err
		}
		o.Items = append(o.Items, item)
	}
	return &o, nil
}

func (r *PostgresOrderRepo) UpdateStatus(ctx context.Context, id string, status domain.OrderStatus) error {
	_, err := r.pool.Exec(ctx, `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`, status, id)
	return err
}

func (r *PostgresOrderRepo) UpdatePayment(ctx context.Context, id string, paymentID string, status domain.OrderStatus) error {
	_, err := r.pool.Exec(ctx, `UPDATE orders SET payment_id = $1, status = $2, updated_at = NOW() WHERE id = $3`, paymentID, status, id)
	return err
}
