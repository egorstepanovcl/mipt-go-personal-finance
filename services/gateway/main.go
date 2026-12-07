package main

import (
	"context"
	"fmt"
	"gateway/internal/api"
	"ledger"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	timeout := api.DefaultTimeout
	if value := os.Getenv("REQUEST_TIMEOUT"); value != "" {
		var err error
		timeout, err = time.ParseDuration(value)
		if err != nil || timeout <= 0 {
			return fmt.Errorf("REQUEST_TIMEOUT must be a positive duration")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s, closeFn, err := ledger.New(ctx)
	if err != nil {
		return err
	}
	defer closeFn()
	log.Println("Gateway listening on :8080")
	return http.ListenAndServe(":8080", api.NewHandler(s, timeout))
}
