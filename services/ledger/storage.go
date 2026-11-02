package ledger

import (
	"errors"
	"sync"
)

var storageMu sync.RWMutex

var ErrBudgetExceeded = errors.New("budget exceeded")

// Reset очищает хранилище и счётчик ID для изоляции тестовых сценариев.
// Тесты, использующие общее хранилище, должны выполняться последовательно.
func Reset() {
	storageMu.Lock()
	defer storageMu.Unlock()
	transactions = nil
	budgets = make(map[string]Budget)
}
