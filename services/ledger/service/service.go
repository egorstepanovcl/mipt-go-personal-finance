package service

import (
	"context"
	"fmt"

	"ledger/domain"
)

type Service interface {
	ImportTransactions(context.Context, []domain.Transaction, int) (ImportSummary, error)
	SetBudget(context.Context, domain.Budget) error
	ListBudgets(context.Context) ([]domain.Budget, error)
	CreateTransaction(context.Context, domain.Transaction) (domain.Transaction, error)
	ListTransactions(context.Context) ([]domain.Transaction, error)
	GetReportSummary(context.Context, string, string) (domain.ReportSummary, error)
}

type ValidationError struct{ Err error }

func (e *ValidationError) Error() string { return e.Err.Error() }
func (e *ValidationError) Unwrap() error { return e.Err }

type application struct {
	repos   domain.Repositories
	work    domain.UnitOfWork
	reports domain.Reports
}

func New(r domain.Repositories, w domain.UnitOfWork, reports domain.Reports) Service {
	return &application{r, w, reports}
}

func (s *application) SetBudget(ctx context.Context, b domain.Budget) error {
	if err := b.Validate(); err != nil {
		return &ValidationError{err}
	}
	return s.work.WithinCategory(ctx, b.Category, func(r domain.Repositories) error { return r.SetBudget(ctx, b) })
}

func (s *application) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	return s.repos.ListBudgets(ctx)
}

func (s *application) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	return s.repos.ListTransactions(ctx)
}

func (s *application) CreateTransaction(ctx context.Context, t domain.Transaction) (domain.Transaction, error) {
	if err := t.Validate(); err != nil {
		return domain.Transaction{}, &ValidationError{err}
	}
	var saved domain.Transaction
	err := s.work.WithinCategory(ctx, t.Category, func(r domain.Repositories) error {
		b, exists, err := r.GetBudget(ctx, t.Category)
		if err != nil {
			return err
		}
		if exists {
			spent, err := r.Sum(ctx, t.Category)
			if err != nil {
				return err
			}
			if int64(t.Amount) > int64(b.Limit)-spent {
				return domain.ErrBudgetExceeded
			}
		}
		saved, err = r.Insert(ctx, t)
		return err
	})
	return saved, err
}

func (s *application) GetReportSummary(ctx context.Context, from, to string) (domain.ReportSummary, error) {
	if s.reports == nil {
		return domain.ReportSummary{}, fmt.Errorf("reports are not configured")
	}
	return s.reports.GetReportSummary(ctx, from, to)
}
