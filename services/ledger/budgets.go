package ledger

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

type Budget struct {
	Category string `json:"category"`
	Limit    int    `json:"limit"` // Лимит в копейках, без привязки к периоду.
}

var budgets = make(map[string]Budget)

func (b Budget) Validate() error {
	if b.Limit <= 0 {
		return errors.New("budget limit must be positive")
	}
	if strings.TrimSpace(b.Category) == "" {
		return errors.New("budget category must not be empty")
	}
	return nil
}

func SetBudget(b Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}
	if database != nil {
		return saveBudget(b)
	}
	if !memoryForTests {
		return ErrNotInitialized
	}
	storageMu.Lock()
	defer storageMu.Unlock()
	budgets[b.Category] = b
	return nil
}

func ListBudgets() ([]Budget, error) {
	if database != nil {
		return fetchBudgets()
	}
	if !memoryForTests {
		return nil, ErrNotInitialized
	}
	storageMu.RLock()
	defer storageMu.RUnlock()
	result := make([]Budget, 0, len(budgets))
	for _, b := range budgets {
		result = append(result, b)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Category < result[j].Category })
	return result, nil
}

func LoadBudgets(r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read budgets: %w", err)
	}

	var loaded []Budget
	if err := json.Unmarshal(data, &loaded); err != nil {
		return fmt.Errorf("parse budgets JSON: %w", err)
	}
	if loaded == nil {
		return fmt.Errorf("parse budgets JSON: expected an array of budgets")
	}
	// Проверяем весь массив до изменения хранилища.
	for i, b := range loaded {
		if err := b.Validate(); err != nil {
			return fmt.Errorf("validate budget %d: %w", i+1, err)
		}
	}
	for _, b := range loaded {
		if err := SetBudget(b); err != nil {
			return err
		}
	}
	return nil
}
