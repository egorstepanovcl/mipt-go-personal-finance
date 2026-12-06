package pg

import (
	"context"
	"database/sql"
	"ledger/domain"
)

func QuerySummary(ctx context.Context, database *sql.DB, from, to string) (domain.ReportSummary, error) {
	report := domain.ReportSummary{From: from, To: to, Categories: make([]domain.CategoryTotal, 0)}
	rows, err := database.QueryContext(ctx, `SELECT category,(SUM(amount)*100)::bigint FROM expenses WHERE date BETWEEN $1 AND $2 GROUP BY category ORDER BY category`, from, to)
	if err != nil {
		return report, err
	}
	defer rows.Close()
	for rows.Next() {
		var value domain.CategoryTotal
		if err := rows.Scan(&value.Category, &value.Amount); err != nil {
			return report, err
		}
		report.Categories = append(report.Categories, value)
		report.Total += value.Amount
	}
	return report, rows.Err()
}
