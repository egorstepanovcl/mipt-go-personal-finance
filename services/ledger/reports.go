package ledger

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"
)

var ErrReportPeriod = errors.New("from and to must be valid YYYY-MM-DD dates, from <= to")

type CategoryTotal struct {
	Category string `json:"category"`
	Amount   int64  `json:"amount"`
}
type ReportSummary struct {
	From       string          `json:"from"`
	To         string          `json:"to"`
	Categories []CategoryTotal `json:"categories"`
	Total      int64           `json:"total"`
}

func GetReportSummary(ctx context.Context, from, to string) (ReportSummary, error) {
	start, e1 := time.Parse(time.DateOnly, from)
	end, e2 := time.Parse(time.DateOnly, to)
	if e1 != nil || e2 != nil || start.IsZero() || end.IsZero() || start.After(end) {
		return ReportSummary{}, ErrReportPeriod
	}
	if database == nil || reportCache == nil {
		return ReportSummary{}, errors.New("PostgreSQL and Redis are not initialized")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	key := "report:summary:" + from + ":" + to
	if data, err := reportCache.Get(ctx, key).Bytes(); err == nil {
		var report ReportSummary
		if json.Unmarshal(data, &report) == nil {
			log.Printf("cache hit %s", key)
			return report, nil
		}
	}
	log.Printf("cache miss %s", key)
	report, err := querySummary(ctx, from, to)
	if err != nil {
		return ReportSummary{}, err
	}
	data, err := json.Marshal(report)
	if err != nil {
		return ReportSummary{}, err
	}
	if err := reportCache.Set(ctx, key, data, 30*time.Second).Err(); err != nil {
		log.Printf("report cache write failed: %v", err)
	}
	return report, nil
}

func querySummary(ctx context.Context, from, to string) (ReportSummary, error) {
	report := ReportSummary{From: from, To: to, Categories: make([]CategoryTotal, 0)}
	rows, err := database.QueryContext(ctx, `SELECT category,(SUM(amount)*100)::bigint FROM expenses WHERE date BETWEEN $1 AND $2 GROUP BY category ORDER BY category`, from, to)
	if err != nil {
		return report, err
	}
	defer rows.Close()
	for rows.Next() {
		var value CategoryTotal
		if err := rows.Scan(&value.Category, &value.Amount); err != nil {
			return report, err
		}
		report.Categories = append(report.Categories, value)
		report.Total += value.Amount
	}
	return report, rows.Err()
}
