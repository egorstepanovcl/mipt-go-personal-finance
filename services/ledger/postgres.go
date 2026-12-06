package ledger

import (
	"ledger/internal/repository/pg"
	"ledger/service"
)

func saveBudget(b Budget) error       { r := pg.New(database); return service.New(r, r, nil).SetBudget(b) }
func fetchBudgets() ([]Budget, error) { return pg.New(database).ListBudgets() }
func insertTransaction(t Transaction) (Transaction, error) {
	r := pg.New(database)
	return service.New(r, r, nil).CreateTransaction(t)
}
func fetchTransactions() ([]Transaction, error) { return pg.New(database).ListTransactions() }
