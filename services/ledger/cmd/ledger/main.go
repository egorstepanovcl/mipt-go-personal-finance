package main

import (
	"context"
	"ledger"
	"log"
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
	values, err := s.ListTransactions(ctx)
	if err != nil {
		return err
	}
	log.Printf("Ledger ready: %d saved transactions", len(values))
	return nil
}
