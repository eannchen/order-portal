package main

import (
	"errors"
	"sync"
	"time"
)

// OrderStatus is the current stage of an order.
type OrderStatus string

// Only pending orders can transition to cancelled.
const (
	OrderPending   OrderStatus = "pending"
	OrderShipped   OrderStatus = "shipped"
	OrderCancelled OrderStatus = "cancelled"
)

// Store errors let the HTTP layer map failures to response status codes.
var (
	errOrderNotFound     = errors.New("order not found")
	errCannotCancelOrder = errors.New("order cannot be cancelled")
)

// Order records its status and the time of a successful cancellation.
type Order struct {
	ID          string      `json:"id"`
	Status      OrderStatus `json:"status"`
	CancelledAt time.Time   `json:"cancelledAt,omitzero"`
}

// orderStore keeps the order state shared by all requests in this process.
type orderStore struct {
	mu     sync.RWMutex
	orders map[string]Order
}

// newOrderStore copies the initial orders into the store's own map.
func newOrderStore(initialOrders ...Order) *orderStore {
	store := &orderStore{orders: make(map[string]Order, len(initialOrders))}
	for _, order := range initialOrders {
		store.orders[order.ID] = order
	}
	return store
}

// get returns a snapshot of the order under a read lock.
func (s *orderStore) get(id string) (Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	order, ok := s.orders[id]
	if !ok {
		return Order{}, errOrderNotFound
	}
	return order, nil
}

// cancel holds a single lock across the status check and update so two requests
// cannot both cancel the same pending order.
func (s *orderStore) cancel(id string) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	order, ok := s.orders[id]
	if !ok {
		return Order{}, errOrderNotFound
	}
	if order.Status != OrderPending {
		return Order{}, errCannotCancelOrder
	}

	order.Status = OrderCancelled
	order.CancelledAt = time.Now().UTC()
	s.orders[id] = order
	return order, nil
}
