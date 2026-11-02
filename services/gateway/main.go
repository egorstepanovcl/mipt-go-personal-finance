package main

import (
	"context"
	"gateway/internal/api"
	"ledger"
	"log"
	"net/http"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ledger.Initialize(ctx); err != nil {
		return err
	}
	defer ledger.Close()
	log.Println("Gateway listening on :8080")
	return http.ListenAndServe(":8080", api.NewHandler())
}
