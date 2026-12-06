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
	s, closeFn, err := ledger.New(ctx)
	if err != nil {
		return err
	}
	defer closeFn()
	log.Println("Gateway listening on :8080")
	return http.ListenAndServe(":8080", api.NewHandler(s))
}
