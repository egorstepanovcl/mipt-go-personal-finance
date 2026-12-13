package pg

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"ledger/domain"
)

type queryer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type Repository struct {
	db *sql.DB
	q  queryer
}

func New(db *sql.DB) *Repository { return &Repository{db, db} }

var _ domain.Repositories = (*Repository)(nil)
var _ domain.UnitOfWork = (*Repository)(nil)

func (r *Repository) WithinCategory(ctx context.Context, category string, fn func(domain.Repositories) error) error {
	ctx, cancel := operationContext(ctx)
	defer cancel()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := lockCategory(ctx, tx, category); err != nil {
		return err
	}
	if err := fn(&Repository{r.db, tx}); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *Repository) SetBudget(ctx context.Context, b domain.Budget) error {
	ctx, cancel := operationContext(ctx)
	defer cancel()
	_, err := r.q.ExecContext(ctx, `INSERT INTO budgets(category,limit_amount) VALUES ($1,$2::numeric/100) ON CONFLICT(category) DO UPDATE SET limit_amount=EXCLUDED.limit_amount`, b.Category, b.Limit)
	return err
}

func (r *Repository) GetBudget(ctx context.Context, category string) (domain.Budget, bool, error) {
	ctx, cancel := operationContext(ctx)
	defer cancel()
	b := domain.Budget{Category: category}
	err := r.q.QueryRowContext(ctx, `SELECT (limit_amount*100)::bigint FROM budgets WHERE category=$1`, category).Scan(&b.Limit)
	if errors.Is(err, sql.ErrNoRows) {
		return b, false, nil
	}
	return b, err == nil, err
}

func (r *Repository) Sum(ctx context.Context, category string) (int64, error) {
	ctx, cancel := operationContext(ctx)
	defer cancel()
	var sum int64
	err := r.q.QueryRowContext(ctx, `SELECT (COALESCE(SUM(amount),0)*100)::bigint FROM expenses WHERE category=$1`, category).Scan(&sum)
	return sum, err
}

func (r *Repository) Insert(ctx context.Context, t domain.Transaction) (domain.Transaction, error) {
	ctx, cancel := operationContext(ctx)
	defer cancel()
	err := r.q.QueryRowContext(ctx, `INSERT INTO expenses(amount,category,description,date) VALUES ($1::numeric/100,$2,$3,$4) RETURNING id`, t.Amount, t.Category, t.Description, t.Date.Format(time.DateOnly)).Scan(&t.ID)
	return t, err
}

func (r *Repository) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	return FetchBudgets(ctx, r.db)
}

func (r *Repository) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	return FetchTransactions(ctx, r.db)
}
