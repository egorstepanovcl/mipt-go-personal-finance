package ledger

import "testing"

func mustTransactions(t *testing.T) []Transaction {
	t.Helper()
	v, err := ListTransactions()
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func mustBudgets(t *testing.T) []Budget {
	t.Helper()
	v, err := ListBudgets()
	if err != nil {
		t.Fatal(err)
	}
	return v
}
