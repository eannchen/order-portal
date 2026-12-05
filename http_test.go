package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestWriteOrder checks the HTTP representation using store results supplied directly.
func TestWriteOrder(t *testing.T) {
	order := Order{ID: "ORD-1001", Status: OrderPending}
	tests := []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{name: "success", status: http.StatusOK},
		{name: "missing order", err: errOrderNotFound, status: http.StatusNotFound, message: "Order not found."},
		{name: "cancellation conflict", err: errCannotCancelOrder, status: http.StatusConflict, message: "Order cannot be cancelled."},
		{name: "unexpected error", err: errors.New("unexpected failure"), status: http.StatusInternalServerError, message: "Something went wrong."},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/api/orders/ORD-1001", nil)
			writeOrder(response, request, order, test.err)

			if response.Code != test.status {
				t.Fatalf("status = %d, want %d", response.Code, test.status)
			}
			if got := response.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, want application/json", got)
			}
			if test.err == nil {
				var got Order
				if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode order: %v", err)
				}
				if got != order {
					t.Fatalf("order = %+v, want %+v", got, order)
				}
				return
			}

			var got errorResponse
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode error response: %v", err)
			}
			if got.Message != test.message {
				t.Fatalf("message = %q, want %q", got.Message, test.message)
			}
		})
	}
}
