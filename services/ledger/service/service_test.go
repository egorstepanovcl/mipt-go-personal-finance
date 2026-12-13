package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"ledger/domain"
)

type fake struct {
	budget domain.Budget
	values []domain.Transaction
}

func (f *fake) SetBudget(ctx context.Context, b domain.Budget) error { f.budget = b; return nil }
func (f *fake) GetBudget(ctx context.Context, c string) (domain.Budget, bool, error) {
	return f.budget, f.budget.Category == c, nil
}

func (f *fake) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	return []domain.Budget{f.budget}, nil
}

func (f *fake) Insert(ctx context.Context, v domain.Transaction) (domain.Transaction, error) {
	v.ID = len(f.values) + 1
	f.values = append(f.values, v)
	return v, nil
}

func (f *fake) Sum(ctx context.Context, c string) (int64, error) {
	var sum int64
	for _, v := range f.values {
		if v.Category == c {
			sum += int64(v.Amount)
		}
	}
	return sum, nil
}

func (f *fake) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	return f.values, nil
}

func (f *fake) WithinCategory(ctx context.Context, _ string, fn func(domain.Repositories) error) error {
	return fn(f)
}

func TestService(t *testing.T) {
	for _, tc := range []struct {
		name    string
		amount  int
		wantErr bool
	}{{"within", 40, false}, {"exact", 50, false}, {"exceeded", 51, true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := &fake{}
			s := New(r, r, nil)
			if err := s.SetBudget(context.Background(), domain.Budget{Category: "Food", Limit: 100}); err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateTransaction(context.Background(), domain.Transaction{Category: "Food", Amount: 50, Date: time.Now()}); err != nil {
				t.Fatal(err)
			}
			_, err := s.CreateTransaction(context.Background(), domain.Transaction{Category: "Food", Amount: tc.amount, Date: time.Now()})
			if errors.Is(err, domain.ErrBudgetExceeded) != tc.wantErr {
				t.Fatalf("error=%v", err)
			}
			if tc.wantErr && len(r.values) != 1 {
				t.Fatal("rejected transaction persisted")
			}
		})
	}
}

func TestValidationBeforeStorage(t *testing.T) {
	r := &fake{}
	s := New(r, r, nil)
	_, err := s.CreateTransaction(context.Background(), domain.Transaction{})
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("error=%v", err)
	}
	if len(r.values) != 0 {
		t.Fatal("invalid write")
	}
	if err := s.SetBudget(context.Background(), domain.Budget{}); !errors.As(err, &invalid) {
		t.Fatalf("error=%v", err)
	}
}
