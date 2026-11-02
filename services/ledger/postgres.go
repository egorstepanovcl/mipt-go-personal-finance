package ledger

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

func operationContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second)
}

// Блокировка категории защищает проверку и вставку даже между разными процессами.
func lockCategory(ctx context.Context, tx *sql.Tx, category string) error {
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", category)
	return err
}

func saveBudget(b Budget) error {
	ctx, cancel := operationContext()
	defer cancel()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = lockCategory(ctx, tx, b.Category); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO budgets(category,limit_amount) VALUES ($1,$2::numeric/100) ON CONFLICT(category) DO UPDATE SET limit_amount=EXCLUDED.limit_amount`, b.Category, b.Limit)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func fetchBudgets() ([]Budget, error) {
	ctx, cancel := operationContext()
	defer cancel()
	rows, err := database.QueryContext(ctx, `SELECT category,(limit_amount*100)::bigint FROM budgets ORDER BY category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Budget, 0)
	for rows.Next() {
		var b Budget
		if err := rows.Scan(&b.Category, &b.Limit); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}

func insertTransaction(value Transaction) (Transaction, error) {
	ctx, cancel := operationContext()
	defer cancel()
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return Transaction{}, err
	}
	defer tx.Rollback()
	if err = lockCategory(ctx, tx, value.Category); err != nil {
		return Transaction{}, err
	}
	if err = checkSQLBudget(ctx, tx, value); err != nil {
		return Transaction{}, err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO expenses(amount,category,description,date) VALUES ($1::numeric/100,$2,$3,$4) RETURNING id`, value.Amount, value.Category, value.Description, value.Date.Format(time.DateOnly)).Scan(&value.ID)
	if err != nil {
		return Transaction{}, err
	}
	if err = tx.Commit(); err != nil {
		return Transaction{}, err
	}
	return value, nil
}

func checkSQLBudget(ctx context.Context, tx *sql.Tx, value Transaction) error {
	var limit, spent int64
	err := tx.QueryRowContext(ctx, `SELECT (limit_amount*100)::bigint FROM budgets WHERE category=$1`, value.Category).Scan(&limit)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, `SELECT (COALESCE(SUM(amount),0)*100)::bigint FROM expenses WHERE category=$1`, value.Category).Scan(&spent)
	if err != nil {
		return err
	}
	if int64(value.Amount) > limit-spent {
		return ErrBudgetExceeded
	}
	return nil
}

func fetchTransactions() ([]Transaction, error) {
	ctx, cancel := operationContext()
	defer cancel()
	rows, err := database.QueryContext(ctx, `SELECT id,(amount*100)::bigint,category,COALESCE(description,''),date FROM expenses ORDER BY date DESC,id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Transaction, 0)
	for rows.Next() {
		var value Transaction
		if err := rows.Scan(&value.ID, &value.Amount, &value.Category, &value.Description, &value.Date); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}
