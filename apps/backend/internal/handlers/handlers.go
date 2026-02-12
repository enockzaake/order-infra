package handlers

import (
	"net/http"

	"infra/internal/response"
)

// Health returns 200 OK with status info. Used for liveness/readiness probes.
func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.MethodNotAllowed(w)
		return
	}
	response.OK(w, map[string]string{"status": "ok"})
}

// Hello returns a greeting. Demonstrates API v1 structure.
func Hello(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.MethodNotAllowed(w)
		return
	}
	response.OK(w, map[string]string{"message": "Hello from minimal Go backend"})
}
