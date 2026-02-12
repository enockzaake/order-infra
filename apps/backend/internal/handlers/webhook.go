package handlers

import (
	"encoding/json"
	"net/http"

	"infra/internal/domain"
	"infra/internal/response"
	"infra/internal/service"
)

type WebhookHandler struct {
	svc *service.OrderService
}

func NewWebhookHandler(svc *service.OrderService) *WebhookHandler {
	return &WebhookHandler{svc: svc}
}

func (h *WebhookHandler) Payment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.MethodNotAllowed(w)
		return
	}

	var payload domain.PaymentWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if payload.OrderID == "" || payload.PaymentID == "" || payload.Status == "" {
		response.Error(w, http.StatusBadRequest, "payment_id, order_id, status required")
		return
	}

	if err := h.svc.HandlePaymentWebhook(r.Context(), payload); err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to process webhook")
		return
	}

	response.OK(w, map[string]string{"received": "ok"})
}
