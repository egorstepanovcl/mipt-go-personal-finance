package ledger

import (
	"context"

	"ledger/internal/cache"
	"ledger/internal/repository/pg"
	"ledger/service"
)

type Service = service.Service

type Metrics = cache.Metrics

func NewMetrics() *Metrics { return cache.NewMetrics() }

func New(ctx context.Context) (Service, func(), error) {
	return NewWithMetrics(ctx, nil)
}

func NewWithMetrics(ctx context.Context, metrics *Metrics) (Service, func(), error) {
	if metrics == nil {
		metrics = NewMetrics()
	}
	db, err := OpenDatabase(ctx)
	if err != nil {
		return nil, nil, err
	}
	c := openCache(ctx, db, metrics)
	repo := pg.New(db)
	if c != nil {
		repo.SetCacheEvents(c)
	}
	app := service.New(repo, repo, &reportProvider{db, c})
	return &cache.Service{Service: app, Cache: c}, func() { c.Close(); db.Close() }, nil
}

type CompatibilityService struct{}

func (s CompatibilityService) ImportTransactions(ctx context.Context, values []Transaction, workers int) (service.ImportSummary, error) {
	return service.Import(ctx, values, workers, s.CreateTransaction)
}

func (CompatibilityService) SetBudget(ctx context.Context, b Budget) error {
	if err := b.Validate(); err != nil {
		return &service.ValidationError{Err: err}
	}
	return SetBudget(b)
}

func (CompatibilityService) ListBudgets(ctx context.Context) ([]Budget, error) { return ListBudgets() }
func (CompatibilityService) CreateTransaction(ctx context.Context, t Transaction) (Transaction, error) {
	if err := t.Validate(); err != nil {
		return Transaction{}, &service.ValidationError{Err: err}
	}
	return CreateTransaction(t)
}

func (CompatibilityService) ListTransactions(ctx context.Context) ([]Transaction, error) {
	return ListTransactions()
}

func (CompatibilityService) GetReportSummary(ctx context.Context, f, t string) (ReportSummary, error) {
	return GetReportSummary(ctx, f, t)
}
