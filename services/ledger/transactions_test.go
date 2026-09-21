package main

import (
	"testing"
	"time"
)

func TestTransactions(t *testing.T) {
	transactions = nil
	t.Cleanup(func() { transactions = nil })
	if got := ListTransactions(); len(got) != 0 {
		t.Fatalf("initial storage is not empty: %v", got)
	}

	date := time.Date(2026, 9, 21, 0, 0, 0, 0, time.UTC)
	want := []Transaction{
		{ID: 1, Amount: 125050, Category: "Food", Description: "Groceries", Date: date},
		{ID: 2, Amount: 6500, Category: "Transport", Description: "Bus", Date: date},
	}
	for _, tx := range want {
		if err := AddTransaction(Transaction{Amount: 0}); err == nil {
			t.Fatal("expected an error for zero amount")
		}
		input := tx
		input.ID = 99 // Идентификатор назначает хранилище, а не вызывающий код.
		if err := AddTransaction(input); err != nil {
			t.Fatalf("AddTransaction: %v", err)
		}
	}

	got := ListTransactions()
	if len(got) != len(want) {
		t.Fatalf("got %d transactions, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("transaction %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	got[0].Amount = 1
	if ListTransactions()[0] != want[0] {
		t.Fatal("changing the returned slice changed storage")
	}
}
