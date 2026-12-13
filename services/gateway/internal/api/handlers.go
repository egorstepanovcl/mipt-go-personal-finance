package api

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"ledger"
	"ledger/service"
)

type Handler struct{ service ledger.Service }

func NewHandler(s ledger.Service, timeouts ...time.Duration) http.Handler {
	duration := DefaultTimeout
	if len(timeouts) > 0 {
		duration = timeouts[0]
	}
	h := &Handler{service: s}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/transactions", methods(h.listTransactions, h.createTransaction))
	mux.HandleFunc("/api/transactions/bulk", h.bulkTransactions)
	mux.HandleFunc("/api/budgets", methods(h.listBudgets, h.createBudget))
	mux.HandleFunc("/api/reports/summary", h.reportSummary)
	mux.HandleFunc("/api/transactions/export.csv", h.exportCSV)
	mux.HandleFunc("/api/transactions/import.csv", h.importCSV)
	mux.HandleFunc("/ping", ping)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return Logging(Timeout(duration, mux))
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

func (h *Handler) createTransaction(w http.ResponseWriter, r *http.Request) {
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

	saved, err := h.service.CreateTransaction(r.Context(), tx)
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

func (h *Handler) listTransactions(w http.ResponseWriter, r *http.Request) {
	values, err := h.service.ListTransactions(r.Context())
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

func (h *Handler) createBudget(w http.ResponseWriter, r *http.Request) {
	var request CreateBudgetRequest
	if err := readJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	budget := request.toDomain()

	if err := h.service.SetBudget(r.Context(), budget); err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, budgetResponse(budget))
}

func (h *Handler) listBudgets(w http.ResponseWriter, r *http.Request) {
	values, err := h.service.ListBudgets(r.Context())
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
	switch status.Code(err) {
	case codes.Unauthenticated:
		writeError(w, 401, "invalid credentials")
		return
	case codes.PermissionDenied:
		writeError(w, 403, "invalid invitation")
		return
	case codes.InvalidArgument:
		writeError(w, 400, status.Convert(err).Message())
		return
	case codes.AlreadyExists, codes.FailedPrecondition, codes.Aborted:
		writeError(w, 409, status.Convert(err).Message())
		return
	case codes.DeadlineExceeded, codes.Canceled:
		writeError(w, 504, "request timed out or canceled")
		return
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		writeError(w, http.StatusGatewayTimeout, "request timed out or canceled")
		return
	}
	var validation *service.ValidationError
	if errors.As(err, &validation) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	log.Printf("Ledger: %v", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func (h *Handler) reportSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, http.StatusMethodNotAllowed, methodNotAllowedMessage)
		return
	}
	report, err := h.service.GetReportSummary(r.Context(), r.URL.Query().Get("from"), r.URL.Query().Get("to"))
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
