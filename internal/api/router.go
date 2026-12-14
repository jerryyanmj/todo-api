// Package api holds the HTTP surface of the todo service.
package api

import (
	"encoding/json"
	"net/http"
	"time"
)

// NewRouter returns the service's HTTP handler.
func NewRouter() http.Handler {
	return newRouter(time.Now)
}

// newRouter returns the service's HTTP handler over a new, empty todo store
// that reads the current time from now.
func newRouter(now func() time.Time) http.Handler {
	h := &todoHandlers{store: newStore(now)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("POST /todos", h.create)
	mux.HandleFunc("GET /todos", h.list)
	mux.HandleFunc("GET /todos/{id}", h.get)
	mux.HandleFunc("PATCH /todos/{id}", h.patch)
	mux.HandleFunc("DELETE /todos/{id}", h.remove)
	return mux
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
