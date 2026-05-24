package main

import (
	"log"
	"net/http"

	"zhang2110/payment-system/internal/handler"
	"zhang2110/payment-system/internal/service"
	"zhang2110/payment-system/internal/store"
)

func main() {
	txStore := store.NewMemoryTransactionStore()
	payService := service.NewPaymentService(txStore)
	h := handler.NewHandler(payService)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	addr := ":8080"
	log.Printf("payment system running on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
