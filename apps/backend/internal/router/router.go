package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"infra/internal/handlers"
)

// Handlers holds injected handlers for the order API.
type Handlers struct {
	Health  http.HandlerFunc
	Hello   http.HandlerFunc
	Order   *handlers.OrderHandler
	Webhook *handlers.WebhookHandler
}

// New returns an http.Handler with all routes registered.
func New(h Handlers) http.Handler {
	r := chi.NewRouter()

	r.Get("/health", h.Health)
	r.Get("/api/v1/hello", h.Hello)

	r.Route("/api/v1/orders", func(r chi.Router) {
		r.Post("/", h.Order.Create)
		r.Get("/{id}", h.Order.Get)
		r.Get("/{id}/status", h.Order.GetStatus)
	})

	r.Post("/api/v1/webhooks/payment", h.Webhook.Payment)

	return r
}
