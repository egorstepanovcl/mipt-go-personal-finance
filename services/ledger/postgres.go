package ledger

import (
	"context"

	"ledger/internal/repository/pg"
	"ledger/service"
)

func saveBudget(b Budget) error {
	r := pg.New(database)
	return service.New(r, r, nil).SetBudget(context.Background(), b)
}

func fetchBudgets() ([]Budget, error) { return pg.New(database).ListBudgets(context.Background()) }
func insertTransaction(t Transaction) (Transaction, error) {
	r := pg.New(database)
	return service.New(r, r, nil).CreateTransaction(context.Background(), t)
}

func fetchTransactions() ([]Transaction, error) {
	return pg.New(database).ListTransactions(context.Background())
}
