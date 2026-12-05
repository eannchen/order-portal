package main

import (
	"log"
	"net/http"
	"time"
)

func main() {
	orders := newOrderStore(Order{ID: "ORD-1001", Status: OrderPending})
	// Bind to loopback so the local service is only reachable from this machine.
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           newHandler(orders),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Orders API listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
