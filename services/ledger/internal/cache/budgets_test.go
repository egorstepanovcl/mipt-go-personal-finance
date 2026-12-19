package cache

import (
	"context"
	"testing"

	"ledger/domain"
	"ledger/service"
)

type source struct {
	service.Service
	reads int
	limit int
}

func (s *source) ListBudgets(context.Context) ([]domain.Budget, error) {
	s.reads++
	return []domain.Budget{{Category: "Food", Limit: s.limit}}, nil
}

func TestWithoutRedis(t *testing.T) {
	base := &source{limit: 100}
	s := &Service{Service: base}
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		b, err := s.ListBudgets(ctx)
		if err != nil || len(b) != 1 || b[0].Limit != 100 {
			t.Fatal(b, err)
		}
	}
	if base.reads != 2 {
		t.Fatal(base.reads)
	}
	r, err := s.Cache.Report(ctx, "2026-01-01", "2026-01-02", func() (domain.ReportSummary, error) { return domain.ReportSummary{Total: 100}, nil })
	if err != nil || r.Total != 100 {
		t.Fatal(r, err)
	}
}
