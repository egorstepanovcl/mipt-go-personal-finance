package ledger

import (
	"context"

	"ledger/domain"
	"ledger/service"
)

type Transaction = domain.Transaction

var transactions []Transaction

func AddTransaction(tx Transaction) error {
	_, err := CreateTransaction(tx)
	return err
}

func CreateTransaction(tx Transaction) (Transaction, error) {
	if err := tx.Validate(); err != nil {
		return Transaction{}, err
	}
	if database != nil {
		return insertTransaction(tx)
	}
	if !memoryForTests {
		return Transaction{}, ErrNotInitialized
	}
	r := memoryRepository{}
	return service.New(r, r, nil).CreateTransaction(context.Background(), tx)
}

func ListTransactions() ([]Transaction, error) {
	if database != nil {
		return fetchTransactions()
	}
	if !memoryForTests {
		return nil, ErrNotInitialized
	}
	storageMu.RLock()
	defer storageMu.RUnlock()
	result := make([]Transaction, len(transactions))
	copy(result, transactions)
	return result, nil
}
