package ledger

import "testing"

func TestRunDemonstration(t *testing.T) {
	resetStorage(t)
	if err := RunDemo(); err != nil {
		t.Fatalf("demonstration failed: %v", err)
	}
	if budgets["Food"].Limit != 500000 || budgets["Transport"].Limit != 300000 {
		t.Fatalf("unexpected example budgets: %v", budgets)
	}
	got := mustTransactions(t)
	if len(got) != 2 {
		t.Fatalf("saved %d transactions, want 2", len(got))
	}
	for i, amount := range []int{200000, 250000} {
		if got[i].ID != i+1 || got[i].Category != "Food" || got[i].Amount != amount {
			t.Errorf("unexpected transaction: %+v", got[i])
		}
	}
}
