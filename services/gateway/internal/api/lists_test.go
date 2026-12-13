package api

import (
	"testing"

	"ledger"
)

func mustTransactions(t *testing.T) []ledger.Transaction {
	t.Helper()
	v, err := ledger.ListTransactions()
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func mustBudgets(t *testing.T) []ledger.Budget {
	t.Helper()
	v, err := ledger.ListBudgets()
	if err != nil {
		t.Fatal(err)
	}
	return v
}
