package main

import (
	"log"
	"net/http"
	"time"

	"github.com/pablopedron/payment-gateway/internal/httpapi"
)

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:8081",
		Handler:           httpapi.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}

	log.Printf("Payment gateway listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
