package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// Embed the frontend so the server can serve it directly from the binary.
//
//go:embed web/*
var webFiles embed.FS

// orderHandler adapts the order store to HTTP requests.
type orderHandler struct {
	orders *orderStore
}

// newHandler serves the order API and frontend from a single origin.
func newHandler(orders *orderStore) http.Handler {
	handler := orderHandler{orders: orders}
	mux := http.NewServeMux()
	registerWebRoutes(mux)
	mux.HandleFunc("GET /api/orders/{id}", handler.getOrder)
	mux.HandleFunc("POST /api/orders/{id}/cancel", handler.cancelOrder)
	return mux
}

// registerWebRoutes gives each embedded asset its own route.
func registerWebRoutes(mux *http.ServeMux) {
	files := map[string]string{
		"GET /{$}":        "web/index.html",
		"GET /app.js":     "web/app.js",
		"GET /styles.css": "web/styles.css",
	}
	for route, file := range files {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, webFiles, file)
		})
	}
}

// getOrder reads the current state of the requested order.
func (h orderHandler) getOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.orders.get(r.PathValue("id"))
	writeOrder(w, r, order, err)
}

// cancelOrder asks the store to cancel the order identified by the URL.
func (h orderHandler) cancelOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.orders.cancel(r.PathValue("id"))
	writeOrder(w, r, order, err)
}

// writeOrder translates store results into the public HTTP response.
func writeOrder(w http.ResponseWriter, r *http.Request, order Order, err error) {
	switch err {
	case nil:
		writeJSON(w, r, http.StatusOK, order)
	case errOrderNotFound:
		writeJSON(w, r, http.StatusNotFound, errorResponse{Message: "Order not found."})
	case errCannotCancelOrder:
		writeJSON(w, r, http.StatusConflict, errorResponse{Message: "Order cannot be cancelled."})
	default:
		log.Printf("Order request failed: %v", err)
		writeJSON(w, r, http.StatusInternalServerError, errorResponse{Message: "Something went wrong."})
	}
}

// errorResponse carries a message the frontend can show to the customer.
type errorResponse struct {
	Message string `json:"message"`
}

// writeJSON logs the same JSON it sends so the terminal reflects the API response.
func writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	payload, err := json.Marshal(body)
	if err != nil {
		log.Printf("%s %s: encode JSON response: %v", r.Method, r.URL.Path, err)
		status = http.StatusInternalServerError
		payload = []byte(`{"message":"Something went wrong."}`)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(append(payload, '\n')); err != nil {
		log.Printf("%s %s: write JSON response: %v", r.Method, r.URL.Path, err)
		return
	}
	log.Printf("%s %s -> %s %s", r.Method, r.URL.Path, formatLogStatus(status), payload)
}

// formatLogStatus highlights the HTTP status when terminal color is enabled.
func formatLogStatus(status int) string {
	label := fmt.Sprintf("%d %s", status, http.StatusText(status))
	if os.Getenv("ORDER_LOG_COLOR") != "1" {
		return label
	}

	switch status / 100 {
	case 2:
		return "\x1b[1;32m" + label + "\x1b[0m"
	case 4:
		return "\x1b[1;33m" + label + "\x1b[0m"
	case 5:
		return "\x1b[1;31m" + label + "\x1b[0m"
	default:
		return label
	}
}
