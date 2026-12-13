package service

import (
	"bytes"
	"context"
	"errors"
	"log"
	"strings"
	"testing"
	"time"
)

type reportFake struct {
	started chan string
	release chan struct{}
	fail    bool
}

func (f *reportFake) Categories(ctx context.Context, _, _ string) ([]string, error) {
	return []string{"Food", "Transport"}, ctx.Err()
}

func (f *reportFake) SumPeriod(ctx context.Context, c, _, _ string) (int64, error) {
	f.started <- c
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-f.release:
	}
	if f.fail && c == "Food" {
		return 0, errors.New("query failed")
	}
	return 100, nil
}

func TestConcurrentReport(t *testing.T) {
	f := &reportFake{started: make(chan string, 2), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		report, err := CalculateReport(context.Background(), f, "2026-01-01", "2026-01-31")
		if err == nil && (report.Total != 200 || len(report.Categories) != 2) {
			err = errors.New("incorrect summary")
		}
		done <- err
	}()
	for i := 0; i < 2; i++ {
		select {
		case <-f.started:
		case <-time.After(time.Second):
			close(f.release)
			t.Fatal("categories were not started concurrently")
		}
	}
	close(f.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestReportCancellationStopsHeartbeat(t *testing.T) {
	var output bytes.Buffer
	old := log.Writer()
	log.SetOutput(&output)
	defer log.SetOutput(old)
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	f := &reportFake{started: make(chan string, 2), release: make(chan struct{})}
	_, err := CalculateReport(ctx, f, "2026-01-01", "2026-01-31")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error=%v", err)
	}
	for _, message := range []string{"report calculation in progress", "report heartbeat stopped"} {
		if !strings.Contains(output.String(), message) {
			t.Fatalf("missing log: %s", message)
		}
	}
}

func TestReportError(t *testing.T) {
	f := &reportFake{started: make(chan string, 2), release: make(chan struct{}), fail: true}
	close(f.release)
	if _, err := CalculateReport(context.Background(), f, "2026-01-01", "2026-01-31"); err == nil {
		t.Fatal("expected query error")
	}
}
