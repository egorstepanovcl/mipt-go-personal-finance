package ledger

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"
)

func resetStorage(t *testing.T) {
	t.Helper()
	transactions = nil
	budgets = make(map[string]Budget)
	t.Cleanup(func() {
		transactions = nil
		budgets = make(map[string]Budget)
	})
}

func addTransaction(t *testing.T, tx Transaction) {
	t.Helper()
	if err := AddTransaction(tx); err != nil {
		t.Fatalf("AddTransaction(%+v): %v", tx, err)
	}
}

func setBudget(t *testing.T, b Budget) {
	t.Helper()
	if err := SetBudget(b); err != nil {
		t.Fatalf("SetBudget(%+v): %v", b, err)
	}
}

func budgetTransaction(category string, amount int) Transaction {
	return Transaction{Category: category, Amount: amount, Date: time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)}
}

func prepareBudgetTest(t *testing.T) {
	t.Helper()
	resetStorage(t)
	setBudget(t, Budget{Category: "Food", Limit: 500000})
	addTransaction(t, budgetTransaction("Food", 200000))
	addTransaction(t, budgetTransaction("Other", 100000))
}

func TestBudgetLimit(t *testing.T) {
	for _, tc := range []struct {
		name     string
		category string
		amount   int
		wantErr  bool
	}{
		{"below limit", "Food", 250000, false},
		{"exact limit", "Food", 300000, false},
		{"over by one kopeck", "Food", 300001, true},
		{"without budget", "Other", 900000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prepareBudgetTest(t)
			err := AddTransaction(budgetTransaction(tc.category, tc.amount))
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestRejectedTransactionPreservesStorage(t *testing.T) {
	prepareBudgetTest(t)
	before := ListTransactions()
	if err := AddTransaction(budgetTransaction("Food", 300001)); err == nil {
		t.Fatal("expected an error for exceeding the budget")
	}
	if !reflect.DeepEqual(ListTransactions(), before) {
		t.Fatal("rejected transaction changed storage")
	}

	addTransaction(t, budgetTransaction("Food", 1))
	got := ListTransactions()
	if len(got) != 3 || got[2].ID != 3 {
		t.Fatalf("unexpected transactions after addition: %+v", got)
	}
}

func TestSetBudgetUpdatesLimit(t *testing.T) {
	resetStorage(t)
	setBudget(t, Budget{Category: "Food", Limit: 100})
	setBudget(t, Budget{Category: "Food", Limit: 200})
	if len(budgets) != 1 {
		t.Fatal("updating a budget created another entry")
	}
	if err := AddTransaction(budgetTransaction("Food", 200)); err != nil {
		t.Fatalf("updated limit was not applied: %v", err)
	}
}

func TestLoadBudgets(t *testing.T) {
	resetStorage(t)
	setBudget(t, Budget{Category: "Food", Limit: 1})
	setBudget(t, Budget{Category: "Other", Limit: 10})
	err := LoadBudgets(strings.NewReader(`[{"category":"Food","limit":500000},{"category":"Transport","limit":300000}]`))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Budget{
		"Food":      {Category: "Food", Limit: 500000},
		"Transport": {Category: "Transport", Limit: 300000},
		"Other":     {Category: "Other", Limit: 10},
	}
	if !reflect.DeepEqual(budgets, want) {
		t.Fatalf("budgets = %v, want %v", budgets, want)
	}
}

func TestLoadBudgetsInvalidData(t *testing.T) {
	for _, input := range []string{
		``, `null`, `{}`, `[{`,
		`[{"category":"Food","limit":100},{"limit":"bad"}]`,
		`[] []`,
		`[{"category":"Food","limit":100},{"category":"Transport","limit":0}]`,
		`[{"category":"Food","limit":100},{"category":"Transport","limit":-1}]`,
		`[{"category":"Food","limit":100},{"category":"","limit":100}]`,
		`[null]`,
	} {
		t.Run(input, func(t *testing.T) {
			resetStorage(t)
			original := Budget{Category: "Food", Limit: 500000}
			setBudget(t, original)
			if err := LoadBudgets(strings.NewReader(input)); err == nil {
				t.Fatal("expected a loading error")
			}
			if len(budgets) != 1 || budgets["Food"] != original {
				t.Fatal("invalid data changed budgets")
			}
		})
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestLoadBudgetsReadError(t *testing.T) {
	resetStorage(t)
	err := LoadBudgets(io.MultiReader(strings.NewReader(`[{"category":"Food","limit":100}]`), failingReader{io.ErrUnexpectedEOF}))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("read error was not preserved: %v", err)
	}
	if len(budgets) != 0 {
		t.Fatal("failed read changed budgets")
	}
}

func TestLoadBudgetsEmptyArray(t *testing.T) {
	resetStorage(t)
	if err := LoadBudgets(strings.NewReader(`[]`)); err != nil {
		t.Fatal(err)
	}
}
