package ledger

import (
	"errors"
	"sync"
)

var storageMu sync.RWMutex
var memoryForTests bool
var ErrNotInitialized = errors.New("Ledger is not initialized; connect PostgreSQL and Redis first")

var ErrBudgetExceeded = errors.New("budget exceeded")

// Reset очищает хранилище и счётчик ID для изоляции тестовых сценариев.
// Тесты, использующие общее хранилище, должны выполняться последовательно.
func Reset() {
	storageMu.Lock()
	defer storageMu.Unlock()
	memoryForTests = true
	transactions = nil
	budgets = make(map[string]Budget)
}
