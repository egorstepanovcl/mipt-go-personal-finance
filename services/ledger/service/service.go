package service

import (
	"context"
	"fmt"
	"ledger/domain"
)

type Service interface {
	SetBudget(domain.Budget) error
	ListBudgets() ([]domain.Budget, error)
	CreateTransaction(domain.Transaction) (domain.Transaction, error)
	ListTransactions() ([]domain.Transaction, error)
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
func (s *application) SetBudget(b domain.Budget) error {
	if err := b.Validate(); err != nil {
		return &ValidationError{err}
	}
	return s.work.WithinCategory(b.Category, func(r domain.Repositories) error { return r.SetBudget(b) })
}
func (s *application) ListBudgets() ([]domain.Budget, error) { return s.repos.ListBudgets() }
func (s *application) ListTransactions() ([]domain.Transaction, error) {
	return s.repos.ListTransactions()
}
func (s *application) CreateTransaction(t domain.Transaction) (domain.Transaction, error) {
	if err := t.Validate(); err != nil {
		return domain.Transaction{}, &ValidationError{err}
	}
	var saved domain.Transaction
	err := s.work.WithinCategory(t.Category, func(r domain.Repositories) error {
		b, exists, err := r.GetBudget(t.Category)
		if err != nil {
			return err
		}
		if exists {
			spent, err := r.Sum(t.Category)
			if err != nil {
				return err
			}
			if int64(t.Amount) > int64(b.Limit)-spent {
				return domain.ErrBudgetExceeded
			}
		}
		saved, err = r.Insert(t)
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
