package api

import (
	"errors"
	"io"
	"ledger"
	"log"
	"net/http"
	"sync"
)

// AddTransaction сохраняет прежнюю сигнатуру error. Сериализуем создание
// через API и чтение назначенного ID, чтобы параллельные POST не перепутали ответы.
var createTransactionMu sync.Mutex

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/transactions", methods(listTransactions, createTransaction))
	mux.HandleFunc("/api/budgets", methods(listBudgets, createBudget))
	mux.HandleFunc("/ping", ping)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return Logging(mux)
}

func ping(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "pong")
}

func createTransaction(w http.ResponseWriter, r *http.Request) {
	var request CreateTransactionRequest
	if err := readJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	tx, err := request.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := tx.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	createTransactionMu.Lock()
	defer createTransactionMu.Unlock()
	if err := ledger.AddTransaction(tx); err != nil {
		transactionError(w, err)
		return
	}
	transactions := ledger.ListTransactions()
	writeJSON(w, http.StatusCreated, transactionResponse(transactions[len(transactions)-1]))
}

func transactionError(w http.ResponseWriter, err error) {
	if errors.Is(err, ledger.ErrBudgetExceeded) {
		writeError(w, http.StatusConflict, "budget exceeded")
		return
	}
	log.Printf("add transaction: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func listTransactions(w http.ResponseWriter, r *http.Request) {
	result := make([]TransactionResponse, 0)
	for _, tx := range ledger.ListTransactions() {
		result = append(result, transactionResponse(tx))
	}
	writeJSON(w, http.StatusOK, result)
}

func createBudget(w http.ResponseWriter, r *http.Request) {
	var request CreateBudgetRequest
	if err := readJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	budget := request.toDomain()
	if err := budget.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := ledger.SetBudget(budget); err != nil {
		log.Printf("set budget: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, budgetResponse(budget))
}

func listBudgets(w http.ResponseWriter, r *http.Request) {
	result := make([]BudgetResponse, 0)
	for _, b := range ledger.ListBudgets() {
		result = append(result, budgetResponse(b))
	}
	writeJSON(w, http.StatusOK, result)
}
