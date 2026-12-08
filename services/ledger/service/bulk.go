package service

import (
	"context"
	"errors"
	"ledger/domain"
	"sort"
	"sync"
	"sync/atomic"
)

const DefaultWorkers = 4
const MaxWorkers = 32

var ErrWorkers = errors.New("workers must be between 1 and 32")

type ImportError struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}
type ImportSummary struct {
	Accepted int64         `json:"accepted"`
	Rejected int64         `json:"rejected"`
	Errors   []ImportError `json:"errors"`
}
type importJob struct {
	index int
	value domain.Transaction
}
type importResult struct {
	index int
	err   error
}

func (s *application) ImportTransactions(ctx context.Context, values []domain.Transaction, workers int) (ImportSummary, error) {
	return Import(ctx, values, workers, s.CreateTransaction)
}

// Import возвращает результаты обработанных элементов даже при отмене.
// Неотправленные задания не считаются отклонёнными.
func Import(ctx context.Context, values []domain.Transaction, workers int, create func(context.Context, domain.Transaction) (domain.Transaction, error)) (ImportSummary, error) {
	summary := ImportSummary{Errors: make([]ImportError, 0)}
	if workers < 1 || workers > MaxWorkers {
		return summary, ErrWorkers
	}
	jobs := make(chan importJob)
	results := make(chan importResult, workers)
	var accepted, rejected atomic.Int64
	collected := make(chan struct{})
	go func() {
		defer close(collected)
		for result := range results {
			if result.err == nil {
				accepted.Add(1)
			} else {
				rejected.Add(1)
				summary.Errors = append(summary.Errors, ImportError{result.index, result.err.Error()})
			}
		}
	}()
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); importWorker(ctx, jobs, results, create) }()
	}
	sendJobs(ctx, jobs, values)
	close(jobs)
	wg.Wait()
	close(results)
	<-collected
	summary.Accepted = accepted.Load()
	summary.Rejected = rejected.Load()
	sort.Slice(summary.Errors, func(i, j int) bool { return summary.Errors[i].Index < summary.Errors[j].Index })
	return summary, ctx.Err()
}
func sendJobs(ctx context.Context, jobs chan<- importJob, values []domain.Transaction) {
	for i, value := range values {
		if ctx.Err() != nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case jobs <- importJob{i, value}:
		}
	}
}
func importWorker(ctx context.Context, jobs <-chan importJob, results chan<- importResult, create func(context.Context, domain.Transaction) (domain.Transaction, error)) {
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			if ctx.Err() != nil {
				return
			}
			_, err := create(ctx, job.value)
			// Коллектор работает до закрытия results, поэтому завершённый результат не теряется при отмене.
			results <- importResult{job.index, err}
		}
	}
}
