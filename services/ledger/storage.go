package ledger

import (
	"errors"
	"sync"
)

var storageMu sync.RWMutex

var ErrBudgetExceeded = errors.New("budget exceeded")
