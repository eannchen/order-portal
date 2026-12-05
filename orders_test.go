package main

import (
	"errors"
	"testing"
)

// TestOrderStoreCancelsPendingOrder checks the returned order and the saved state.
func TestOrderStoreCancelsPendingOrder(t *testing.T) {
	order := Order{ID: "ORD-1001", Status: OrderPending}
	store := newOrderStore(order)

	cancelled, err := store.cancel(order.ID)
	if err != nil {
		t.Fatalf("cancel order: %v", err)
	}
	if cancelled.ID != order.ID || cancelled.Status != OrderCancelled || cancelled.CancelledAt.IsZero() {
		t.Fatalf("cancelled order = %+v, want order %s with cancelled status and a timestamp", cancelled, order.ID)
	}

	stored, err := store.get(order.ID)
	if err != nil {
		t.Fatalf("get cancelled order: %v", err)
	}
	if stored != cancelled {
		t.Fatalf("stored order = %+v, want %+v", stored, cancelled)
	}
}

// TestOrderStoreRejectsCancellationForShippedOrder checks that rejection leaves the stored order intact.
func TestOrderStoreRejectsCancellationForShippedOrder(t *testing.T) {
	order := Order{ID: "ORD-SHIPPED", Status: OrderShipped}
	store := newOrderStore(order)

	if _, err := store.cancel(order.ID); !errors.Is(err, errCannotCancelOrder) {
		t.Fatalf("cancel shipped order error = %v, want %v", err, errCannotCancelOrder)
	}

	stored, err := store.get(order.ID)
	if err != nil {
		t.Fatalf("get shipped order: %v", err)
	}
	if stored != order {
		t.Fatalf("stored order = %+v, want %+v", stored, order)
	}
}
