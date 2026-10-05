package main

import (
	"errors"
	"fmt"
	"time"
)

type Transaction struct {
	ID          int
	Amount      int // Сумма в копейках.
	Category    string
	Description string
	Date        time.Time
}

var transactions []Transaction

func AddTransaction(tx Transaction) error {
	if tx.Amount == 0 {
		return errors.New("transaction amount must not be zero")
	}
	if budget, ok := budgets[tx.Category]; ok {
		var spent int
		for _, saved := range transactions {
			if saved.Category == tx.Category {
				spent += saved.Amount
			}
		}
		if spent+tx.Amount > budget.Limit {
			return fmt.Errorf("budget exceeded for category %q (limit: %d kopecks)", tx.Category, budget.Limit)
		}
	}
	tx.ID = len(transactions) + 1
	transactions = append(transactions, tx)
	return nil
}

func ListTransactions() []Transaction {
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result
}
