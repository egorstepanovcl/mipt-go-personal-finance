package main

import (
	"encoding/json"
	"fmt"
	"io"
)

type Budget struct {
	Category string `json:"category"`
	Limit    int    `json:"limit"` // Лимит в копейках, без привязки к периоду.
}

var budgets = make(map[string]Budget)

func SetBudget(b Budget) {
	budgets[b.Category] = b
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
	for _, b := range loaded {
		SetBudget(b)
	}
	return nil
}
