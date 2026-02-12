package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"infra/internal/handlers"
	"infra/internal/queue"
	"infra/internal/repository"
	"infra/internal/service"
)

func testHandlers() Handlers {
	repo := repository.NewMemoryOrderRepo()
	pub := queue.NewNoopPublisher()
	eventLogger := &queue.NoopEventLogger{}
	svc := service.NewOrderService(repo, pub, eventLogger)
	return Handlers{
		Health:  handlers.Health,
		Hello:   handlers.Hello,
		Order:   handlers.NewOrderHandler(svc),
		Webhook: handlers.NewWebhookHandler(svc),
	}
}

func TestRouter_Health(t *testing.T) {
	r := New(testHandlers())
	srv := httptest.NewServer(r)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestRouter_Hello(t *testing.T) {
	r := New(testHandlers())
	srv := httptest.NewServer(r)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/hello")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestRouter_NotFound(t *testing.T) {
	r := New(testHandlers())
	srv := httptest.NewServer(r)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/nonexistent")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}
