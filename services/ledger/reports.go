package ledger

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/redis/go-redis/v9"

	"ledger/domain"
	"ledger/internal/repository/pg"
	"ledger/service"
)

var ErrReportPeriod = errors.New("from and to must be valid YYYY-MM-DD dates, from <= to")

type CategoryTotal = domain.CategoryTotal
type ReportSummary = domain.ReportSummary

type reportProvider struct {
	database    *sql.DB
	reportCache *redis.Client
}

func GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error) {
	return (&reportProvider{database, reportCache}).GetReportSummary(ctx, from, to)
}

func (p *reportProvider) GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error) {
	start, e1 := time.Parse(time.DateOnly, from)
	end, e2 := time.Parse(time.DateOnly, to)
	if e1 != nil || e2 != nil || start.IsZero() || end.IsZero() || start.After(end) {
		return ReportSummary{}, ErrReportPeriod
	}
	if p.database == nil || p.reportCache == nil {
		return ReportSummary{}, errors.New("PostgreSQL and Redis are not initialized")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	key := "report:summary:" + from + ":" + to
	if data, err := p.reportCache.Get(ctx, key).Bytes(); err == nil {
		var report ReportSummary
		if json.Unmarshal(data, &report) == nil {
			log.Printf("cache hit %s", key)
			return report, nil
		}
	}
	log.Printf("cache miss %s", key)
	report, err := service.CalculateReport(ctx, pg.New(p.database), from, to)
	if err != nil {
		return ReportSummary{}, err
	}
	budgets, err := pg.New(p.database).ListBudgets(ctx)
	if err != nil {
		return ReportSummary{}, err
	}
	limits := make(map[string]int, len(budgets))
	for _, b := range budgets {
		limits[b.Category] = b.Limit
	}
	for i, c := range report.Categories {
		if limit := limits[c.Category]; limit > 0 {
			percent := float64(c.Amount) * 100 / float64(limit)
			report.Categories[i].BudgetPercent = &percent
		}
	}
	data, err := json.Marshal(report)
	if err != nil {
		return ReportSummary{}, err
	}
	if err := p.reportCache.Set(ctx, key, data, 30*time.Second).Err(); err != nil {
		log.Printf("report cache write failed: %v", err)
	}
	return report, nil
}
