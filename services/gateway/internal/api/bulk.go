package api

import (
	"net/http"
	"strconv"

	"ledger/domain"
	"ledger/service"
)

func (h *Handler) bulkTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeError(w, http.StatusMethodNotAllowed, methodNotAllowedMessage)
		return
	}
	workers := service.DefaultWorkers
	if value := r.URL.Query().Get("workers"); value != "" {
		var err error
		workers, err = strconv.Atoi(value)
		if err != nil || workers < 1 || workers > service.MaxWorkers {
			writeError(w, 400, service.ErrWorkers.Error())
			return
		}
	}
	var requests []CreateTransactionRequest
	if err := readJSON(w, r, &requests); err != nil {
		writeError(w, 400, err.Error())
		return
	}
	if requests == nil {
		writeError(w, 400, "request body must be an array")
		return
	}
	values := make([]domain.Transaction, len(requests))
	for i, request := range requests {
		value, err := request.toDomain()
		if err != nil {
			value = domain.Transaction{Amount: request.Amount, Category: request.Category, Description: request.Description}
		}
		values[i] = value
	}
	summary, err := h.service.ImportTransactions(r.Context(), values, workers)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}
