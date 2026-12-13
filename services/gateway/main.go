package main

import (
	"context"
	"errors"
	"fmt"
	"gateway/internal/api"
	"gateway/internal/remote"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	timeout := api.DefaultTimeout
	if v := os.Getenv("REQUEST_TIMEOUT"); v != "" {
		var err error
		timeout, err = time.ParseDuration(v)
		if err != nil || timeout <= 0 {
			return fmt.Errorf("REQUEST_TIMEOUT must be a positive duration")
		}
	}
	addr := os.Getenv("LEDGER_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()
	health := healthpb.NewHealthClient(conn)
	handler := api.NewHandler(remote.New(conn), timeout)
	mux := http.NewServeMux()
	mux.Handle("/", handler)
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		if ctx.Err() != nil {
			http.Error(w, "shutting down", 503)
			return
		}
		c, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		v, e := health.Check(c, &healthpb.HealthCheckRequest{})
		if e != nil || v.GetStatus() != healthpb.HealthCheckResponse_SERVING {
			http.Error(w, "ledger unavailable", 503)
			return
		}
		w.Write([]byte("ready"))
	})
	port := os.Getenv("GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	log.Printf("Gateway listening on :%s; Ledger target %s", port, addr)
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdown); err != nil {
		server.Close()
		return err
	}
	return nil
}
