package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestCancelOrderRetry exercises both cancellation requests against the same order.
func TestCancelOrderRetry(t *testing.T) {
	handler := newHandler(newOrderStore(Order{ID: "ORD-1001", Status: OrderPending}))
	orderPath := "/api/orders/ORD-1001"
	cancelPath := orderPath + "/cancel"

	var first Order
	requestJSON(t, handler, http.MethodPost, cancelPath, http.StatusOK, &first)
	if first.Status != OrderCancelled || first.CancelledAt.IsZero() {
		t.Fatalf("first cancellation = %+v, want a cancelled order with a timestamp", first)
	}

	var retry errorResponse
	requestJSON(t, handler, http.MethodPost, cancelPath, http.StatusConflict, &retry)
	if retry.Message != "Order cannot be cancelled." {
		t.Fatalf("retry message = %q", retry.Message)
	}

	// Read the order back to check that the rejected request did not change it.
	var current Order
	requestJSON(t, handler, http.MethodGet, orderPath, http.StatusOK, &current)
	if current.ID != first.ID || current.Status != first.Status || !current.CancelledAt.Equal(first.CancelledAt) {
		t.Fatalf("order after retry = %+v, want %+v", current, first)
	}
}

// requestJSON sends a request through the router and decodes its response.
func requestJSON(t *testing.T, handler http.Handler, method, path string, status int, body any) {
	t.Helper()

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(method, path, nil))

	if response.Code != status {
		t.Fatalf("%s %s returned %d, want %d. Body: %s", method, path, response.Code, status, response.Body)
	}
	if err := json.Unmarshal(response.Body.Bytes(), body); err != nil {
		t.Fatalf("decode %s %s response: %v", method, path, err)
	}
}

// TestOrderRequestErrors checks how real store errors reach API callers.
func TestOrderRequestErrors(t *testing.T) {
	handler := newHandler(newOrderStore(Order{ID: "ORD-SHIPPED", Status: OrderShipped}))
	tests := []struct {
		name    string
		method  string
		path    string
		status  int
		message string
	}{
		{"cancel shipped order", http.MethodPost, "/api/orders/ORD-SHIPPED/cancel", http.StatusConflict, "Order cannot be cancelled."},
		{"cancel missing order", http.MethodPost, "/api/orders/missing/cancel", http.StatusNotFound, "Order not found."},
		{"get missing order", http.MethodGet, "/api/orders/missing", http.StatusNotFound, "Order not found."},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var response errorResponse
			requestJSON(t, handler, test.method, test.path, test.status, &response)
			if response.Message != test.message {
				t.Fatalf("message = %q, want %q", response.Message, test.message)
			}
		})
	}
}

// TestWebRoutesServeEmbeddedAssets checks that the router serves the page and its assets.
func TestWebRoutesServeEmbeddedAssets(t *testing.T) {
	handler := newHandler(newOrderStore())

	for _, path := range []string{"/", "/app.js", "/styles.css"} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusOK || response.Body.Len() == 0 {
				t.Fatalf("GET %s returned %d with %d bytes, want 200 and a nonempty body", path, response.Code, response.Body.Len())
			}
		})
	}
}
