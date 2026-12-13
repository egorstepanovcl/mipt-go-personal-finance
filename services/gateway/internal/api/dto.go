package api

import (
	"fmt"
	"time"

	"ledger"
)

type CreateTransactionRequest struct {
	Amount      int    `json:"amount"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Date        string `json:"date"`
}

type TransactionResponse struct {
	ID          int    `json:"id"`
	Amount      int    `json:"amount"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Date        string `json:"date"`
}

type CreateBudgetRequest struct {
	Category string `json:"category"`
	Limit    int    `json:"limit"`
}

type BudgetResponse struct {
	Category string `json:"category"`
	Limit    int    `json:"limit"`
}

func (r CreateTransactionRequest) toDomain() (ledger.Transaction, error) {
	date, err := time.Parse(time.DateOnly, r.Date)
	if err != nil {
		return ledger.Transaction{}, fmt.Errorf("date must be a valid date in YYYY-MM-DD format")
	}
	return ledger.Transaction{Amount: r.Amount, Category: r.Category, Description: r.Description, Date: date}, nil
}

func transactionResponse(tx ledger.Transaction) TransactionResponse {
	return TransactionResponse{ID: tx.ID, Amount: tx.Amount, Category: tx.Category, Description: tx.Description, Date: tx.Date.Format(time.DateOnly)}
}

func (r CreateBudgetRequest) toDomain() ledger.Budget {
	return ledger.Budget{Category: r.Category, Limit: r.Limit}
}

func budgetResponse(b ledger.Budget) BudgetResponse {
	return BudgetResponse{Category: b.Category, Limit: b.Limit}
}
