package ledger

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	budgetcache "ledger/internal/cache"
	"ledger/internal/repository/pg"
	"ledger/service"
	"log"
	"os"
	"strconv"
)

type Service = service.Service

func New(ctx context.Context) (Service, func(), error) {
	db, err := OpenDatabase(ctx)
	if err != nil {
		return nil, nil, err
	}
	index, err := strconv.Atoi(envDefault("REDIS_DB", "0"))
	if err != nil || index < 0 {
		db.Close()
		return nil, nil, fmt.Errorf("invalid REDIS_DB")
	}
	cache := redis.NewClient(&redis.Options{Addr: envDefault("REDIS_ADDR", "localhost:6379"), DB: index, Password: os.Getenv("REDIS_PASSWORD")})
	closeFn := func() { cache.Close(); db.Close() }
	if err := cache.Ping(ctx).Err(); err != nil {
		closeFn()
		return nil, nil, err
	}
	repo := pg.New(db)
	log.Println("Ledger connected to PostgreSQL and Redis")
	return &budgetcache.Budgets{Service: service.New(repo, repo, &reportProvider{db, cache}), Redis: cache}, closeFn, nil
}

// CompatibilityService сохраняет пакетный API предыдущих домашних заданий в тестах.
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
