package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"ledger"
	pb "ledger/ledger/v1"
	"ledger/rpc"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	s, closeFn, err := ledger.New(startup)
	if err != nil {
		return err
	}
	defer closeFn()
	port := os.Getenv("LEDGER_PORT")
	if port == "" {
		port = "50051"
	}
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return err
	}
	server := grpc.NewServer()
	pb.RegisterLedgerServiceServer(server, &rpc.Server{Service: s})
	h := health.NewServer()
	healthpb.RegisterHealthServer(server, h)
	h.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	done := make(chan error, 1)
	go func() { done <- server.Serve(ln) }()
	log.Printf("Ledger listening on :%s", port)
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	h.Shutdown()
	stopped := make(chan struct{})
	go func() { server.GracefulStop(); close(stopped) }()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		server.Stop()
		<-stopped
	}
	return nil
}
