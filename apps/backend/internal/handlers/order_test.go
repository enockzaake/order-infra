package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"infra/internal/domain"
	"infra/internal/queue"
	"infra/internal/repository"
	"infra/internal/service"
)

func setupOrderHandler() *OrderHandler {
	repo := repository.NewMemoryOrderRepo()
	pub := queue.NewNoopPublisher()
	eventLogger := &queue.NoopEventLogger{}
	svc := service.NewOrderService(repo, pub, eventLogger)
	return NewOrderHandler(svc)
}

func TestOrderHandler_Create(t *testing.T) {
	h := setupOrderHandler()

	body := domain.CreateOrderRequest{
		CustomerEmail: "test@example.com",
		ShippingAddr: domain.ShippingAddress{
			Line1:      "123 Main St",
			City:       "Boston",
			State:      "MA",
			PostalCode: "02101",
			Country:    "US",
		},
		Items: []domain.OrderItem{
			{ProductSKU: "SKU-001", Quantity: 2, UnitPriceCents: 1999},
		},
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("got status %d, want 200", rec.Code)
	}

	var resp struct {
		Status string `json:"status"`
		Data   struct {
			ID            string `json:"id"`
			CustomerEmail string `json:"customer_email"`
			Status        string `json:"status"`
			TotalCents    int64  `json:"total_cents"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "ok" || resp.Data.ID == "" || resp.Data.TotalCents != 3998 {
		t.Errorf("got %+v", resp)
	}
}

func TestOrderHandler_Create_Invalid(t *testing.T) {
	h := setupOrderHandler()

	body := domain.CreateOrderRequest{
		CustomerEmail: "test@example.com",
		Items:         []domain.OrderItem{},
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want 400", rec.Code)
	}
}
