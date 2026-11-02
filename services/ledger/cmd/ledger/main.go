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
	if err := ledger.Initialize(ctx); err != nil {
		return err
	}
	defer ledger.Close()
	values, err := ledger.ListTransactions()
	if err != nil {
		return err
	}
	log.Printf("Ledger ready: %d saved transactions", len(values))
	return nil
}
