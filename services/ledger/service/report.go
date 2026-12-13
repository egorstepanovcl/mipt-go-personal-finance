package service

import (
	"context"
	"log"
	"sync"
	"time"

	"ledger/domain"
)

type ReportSource interface {
	Categories(context.Context, string, string) ([]string, error)
	SumPeriod(context.Context, string, string, string) (int64, error)
}

func CalculateReport(ctx context.Context, source ReportSource, from, to string) (domain.ReportSummary, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopHeartbeat := heartbeat(ctx)
	defer stopHeartbeat()
	report := domain.ReportSummary{From: from, To: to, Categories: make([]domain.CategoryTotal, 0)}
	categories, err := source.Categories(ctx, from, to)
	if err != nil {
		return report, err
	}
	values := make([]domain.CategoryTotal, len(categories))
	errs := make([]error, len(categories))
	var wg sync.WaitGroup
	for i, category := range categories {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ctx.Err() != nil {
				return
			}
			sum, err := source.SumPeriod(ctx, category, from, to)
			if err != nil {
				errs[i] = err
				cancel()
				return
			}
			values[i] = domain.CategoryTotal{Category: category, Amount: sum}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return report, err
		}
	}
	if err := ctx.Err(); err != nil {
		return report, err
	}
	report.Categories = values
	for _, value := range values {
		report.Total += value.Amount
	}
	return report, nil
}

func heartbeat(ctx context.Context) func() {
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer close(stopped)
		defer ticker.Stop()
		defer log.Println("report heartbeat stopped")
		for {
			select {
			case <-ctx.Done():
				return
			case <-done:
				return
			case <-ticker.C:
				log.Println("report calculation in progress")
			}
		}
	}()
	return func() { close(done); <-stopped }
}
