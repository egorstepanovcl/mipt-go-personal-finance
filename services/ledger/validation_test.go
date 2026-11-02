package ledger

import (
	"reflect"
	"testing"
	"time"
)

func TestTransactionValidation(t *testing.T) {
	date := time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		tx   Transaction
	}{
		{"zero amount", Transaction{Amount: 0, Category: "Food", Date: date}},
		{"negative amount", Transaction{Amount: -1, Category: "Food", Date: date}},
		{"empty category", Transaction{Amount: 1, Date: date}},
		{"blank category", Transaction{Amount: 1, Category: " \t", Date: date}},
		{"zero date", Transaction{Amount: 1, Category: "Food"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetStorage(t)
			addTransaction(t, budgetTransaction("Food", 100))
			before := mustTransactions(t)
			if err := tc.tx.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
			if err := AddTransaction(tc.tx); err == nil {
				t.Fatal("expected addition to fail")
			}
			if !reflect.DeepEqual(mustTransactions(t), before) {
				t.Fatal("invalid transaction changed storage")
			}
		})
	}
}

func TestBudgetValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		b    Budget
	}{
		{"zero limit", Budget{Category: "Food"}},
		{"negative limit", Budget{Category: "Food", Limit: -1}},
		{"empty category", Budget{Limit: 100}},
		{"blank category", Budget{Category: " \t", Limit: 100}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetStorage(t)
			original := Budget{Category: "Food", Limit: 500000}
			setBudget(t, original)
			if err := tc.b.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
			if err := SetBudget(tc.b); err == nil {
				t.Fatal("expected budget update to fail")
			}
			if !reflect.DeepEqual(budgets, map[string]Budget{"Food": original}) {
				t.Fatal("invalid budget changed storage")
			}
		})
	}
}

func TestCheckValid(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   Validatable
		wantErr bool
	}{
		{"valid transaction", budgetTransaction("Food", 1), false},
		{"invalid transaction", Transaction{}, true},
		{"valid budget", Budget{Category: "Food", Limit: 1}, false},
		{"invalid budget", Budget{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := CheckValid(tc.value); (err != nil) != tc.wantErr {
				t.Fatalf("CheckValid error = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}
