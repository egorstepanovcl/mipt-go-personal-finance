package ledger

import (
	"errors"
	"fmt"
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

var transactions []Transaction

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

func AddTransaction(tx Transaction) error {
	if err := tx.Validate(); err != nil {
		return err
	}
	storageMu.Lock()
	defer storageMu.Unlock()
	if budget, ok := budgets[tx.Category]; ok {
		var spent int
		for _, saved := range transactions {
			if saved.Category == tx.Category {
				spent += saved.Amount
			}
		}
		if tx.Amount > budget.Limit-spent {
			return fmt.Errorf("%w for category %q (limit: %d kopecks)", ErrBudgetExceeded, tx.Category, budget.Limit)
		}
	}
	tx.ID = len(transactions) + 1
	transactions = append(transactions, tx)
	return nil
}

func ListTransactions() []Transaction {
	storageMu.RLock()
	defer storageMu.RUnlock()
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result
}
