package api

import (
	"errors"
	"io"
	"ledger"
	"log"
	"net/http"
)

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/transactions", methods(listTransactions, createTransaction))
	mux.HandleFunc("/api/budgets", methods(listBudgets, createBudget))
	mux.HandleFunc("/api/reports/summary", reportSummary)
	mux.HandleFunc("/ping", ping)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return Logging(mux)
}

func ping(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, methodNotAllowedMessage)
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
	saved, err := ledger.CreateTransaction(tx)
	if err != nil {
		transactionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, transactionResponse(saved))
}

func transactionError(w http.ResponseWriter, err error) {
	if errors.Is(err, ledger.ErrBudgetExceeded) {
		writeError(w, http.StatusConflict, "budget exceeded")
		return
	}
	internalError(w, err)
}

func listTransactions(w http.ResponseWriter, r *http.Request) {
	values, err := ledger.ListTransactions()
	if err != nil {
		internalError(w, err)
		return
	}
	result := make([]TransactionResponse, 0)
	for _, tx := range values {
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
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, budgetResponse(budget))
}

func listBudgets(w http.ResponseWriter, r *http.Request) {
	values, err := ledger.ListBudgets()
	if err != nil {
		internalError(w, err)
		return
	}
	result := make([]BudgetResponse, 0)
	for _, b := range values {
		result = append(result, budgetResponse(b))
	}
	writeJSON(w, http.StatusOK, result)
}

func internalError(w http.ResponseWriter, err error) {
	log.Printf("Ledger: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func reportSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, methodNotAllowedMessage)
		return
	}
	report, err := ledger.GetReportSummary(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if errors.Is(err, ledger.ErrReportPeriod) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}
