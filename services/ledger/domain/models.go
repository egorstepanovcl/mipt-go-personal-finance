package domain

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Transaction struct {
	ID          int
	Amount      int // Сумма в копейках.
	Category    string
	Description string
	Date        time.Time
}

func (t Transaction) Validate() error {
	if t.Amount <= 0 {
		return errors.New("transaction amount must be positive")
	}
	if strings.TrimSpace(t.Category) == "" {
		return errors.New("transaction category must not be empty")
	}
	if t.Date.IsZero() {
		return errors.New("transaction date must not be zero")
	}
	return nil
}

type Budget struct {
	Category string `json:"category"`
	Limit    int    `json:"limit"` // Лимит в копейках, без привязки к периоду.
}

func (b Budget) Validate() error {
	if b.Limit <= 0 {
		return errors.New("budget limit must be positive")
	}
	if strings.TrimSpace(b.Category) == "" {
		return errors.New("budget category must not be empty")
	}
	return nil
}

var ErrBudgetExceeded = errors.New("budget exceeded")

type Budgets interface {
	SetBudget(context.Context, Budget) error
	GetBudget(context.Context, string) (Budget, bool, error)
	ListBudgets(context.Context) ([]Budget, error)
}

type Expenses interface {
	Insert(context.Context, Transaction) (Transaction, error)
	ListTransactions(context.Context) ([]Transaction, error)
	Sum(context.Context, string) (int64, error)
}

type Repositories interface {
	Budgets
	Expenses
}

type UnitOfWork interface {
	WithinCategory(context.Context, string, func(Repositories) error) error
}

type Reports interface {
	GetReportSummary(context.Context, string, string) (ReportSummary, error)
}

type CategoryTotal struct {
	BudgetPercent *float64 `json:"budget_percent,omitempty"`
	Category      string   `json:"category"`
	Amount        int64    `json:"amount"`
}

type ReportSummary struct {
	From       string          `json:"from"`
	To         string          `json:"to"`
	Categories []CategoryTotal `json:"categories"`
	Total      int64           `json:"total"`
}
