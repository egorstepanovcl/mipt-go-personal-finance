package pg

import (
	"context"
	"database/sql"
	"time"

	"ledger/domain"
)

func operationContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, 5*time.Second)
}

// Блокировка категории защищает проверку и вставку даже между разными процессами.
func lockCategory(ctx context.Context, tx *sql.Tx, category string) error {
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", category)
	return err
}

func FetchBudgets(parent context.Context, database *sql.DB) ([]domain.Budget, error) {
	ctx, cancel := operationContext(parent)
	defer cancel()
	rows, err := database.QueryContext(ctx, `SELECT category,(limit_amount*100)::bigint FROM budgets ORDER BY category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Budget, 0)
	for rows.Next() {
		var b domain.Budget
		if err := rows.Scan(&b.Category, &b.Limit); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

func FetchTransactions(parent context.Context, database *sql.DB) ([]domain.Transaction, error) {
	ctx, cancel := operationContext(parent)
	defer cancel()
	rows, err := database.QueryContext(ctx, `SELECT id,(amount*100)::bigint,category,COALESCE(description,''),date FROM expenses ORDER BY date DESC,id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Transaction, 0)
	for rows.Next() {
		var value domain.Transaction
		if err := rows.Scan(&value.ID, &value.Amount, &value.Category, &value.Description, &value.Date); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}
