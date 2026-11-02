package ledger

import "testing"

func TestTransactionValidate(t *testing.T) {
	t.Parallel()
	valid := budgetTransaction("Food", 100)
	zeroDate := valid
	zeroDate.Date = Transaction{}.Date
	for _, tc := range []struct {
		name    string
		value   Transaction
		wantErr bool
	}{
		{"valid", valid, false},
		{"zero_amount", budgetTransaction("Food", 0), true},
		{"negative_amount", budgetTransaction("Food", -1), true},
		{"empty_category", budgetTransaction("", 100), true},
		{"blank_category", budgetTransaction(" \t", 100), true},
		{"zero_date", zeroDate, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := tc.value.Validate(); (err != nil) != tc.wantErr {
				t.Fatalf("Validate() = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		value   Budget
		wantErr bool
	}{
		{"valid", Budget{Category: "Food", Limit: 100}, false},
		{"zero_limit", Budget{Category: "Food", Limit: 0}, true},
		{"negative_limit", Budget{Category: "Food", Limit: -1}, true},
		{"empty_category", Budget{Limit: 100}, true},
		{"blank_category", Budget{Category: " \t", Limit: 100}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if err := tc.value.Validate(); (err != nil) != tc.wantErr {
				t.Fatalf("Validate() = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}

func TestReset(t *testing.T) {
	resetStorage(t)
	setBudget(t, Budget{Category: "Food", Limit: 100})
	addTransaction(t, budgetTransaction("Food", 100))
	Reset()
	if len(mustBudgets(t)) != 0 || len(mustTransactions(t)) != 0 {
		t.Fatal("Reset did not clear both collections")
	}
	addTransaction(t, budgetTransaction("Food", 200))
	if got := mustTransactions(t)[0].ID; got != 1 {
		t.Fatalf("first ID after Reset = %d, want 1", got)
	}
}
