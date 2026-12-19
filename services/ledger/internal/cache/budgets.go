package cache

import (
	"context"
	"fmt"
	"time"

	"ledger/domain"
	"ledger/service"
)

type Service struct {
	service.Service
	Cache *Cache
}

func (s *Service) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	valid := func(v []domain.Budget) bool { return v != nil }
	return load(ctx, s.Cache, "budgets", budgetKey, 15*time.Second, valid, func() ([]domain.Budget, error) {
		return s.Service.ListBudgets(ctx)
	})
}

func (c *Cache) Report(ctx context.Context, from, to string, source func() (domain.ReportSummary, error)) (domain.ReportSummary, error) {
	key := func(v int64) string {
		return fmt.Sprintf("report:summary:v%d:%s:%s", v, from, to)
	}
	valid := func(r domain.ReportSummary) bool {
		return r.From == from && r.To == to && r.Categories != nil
	}
	return load(ctx, c, "reports", key, 30*time.Second, valid, source)
}
