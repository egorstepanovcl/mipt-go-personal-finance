package ledger

import (
	"context"
	"ledger/domain"
)

// Адаптер памяти используется только совместимым API тестов прежних заданий.
type memoryRepository struct{}

func (memoryRepository) WithinCategory(ctx context.Context, _ string, fn func(domain.Repositories) error) error {
	storageMu.Lock()
	defer storageMu.Unlock()
	return fn(memoryRepository{})
}
func (memoryRepository) GetBudget(ctx context.Context, c string) (Budget, bool, error) {
	b, ok := budgets[c]
	return b, ok, nil
}
func (memoryRepository) SetBudget(ctx context.Context, b Budget) error {
	budgets[b.Category] = b
	return nil
}
func (memoryRepository) ListBudgets(ctx context.Context) ([]Budget, error) { return ListBudgets() }
func (memoryRepository) ListTransactions(ctx context.Context) ([]Transaction, error) {
	return ListTransactions()
}
func (memoryRepository) Sum(ctx context.Context, c string) (int64, error) {
	var sum int64
	for _, v := range transactions {
		if v.Category == c {
			sum += int64(v.Amount)
		}
	}
	return sum, nil
}
func (memoryRepository) Insert(ctx context.Context, v Transaction) (Transaction, error) {
	v.ID = len(transactions) + 1
	transactions = append(transactions, v)
	return v, nil
}
