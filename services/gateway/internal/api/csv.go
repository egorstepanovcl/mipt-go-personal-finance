package api

import (
	"encoding/csv"
	"net/http"
	"slices"
	"strconv"
	"time"

	"ledger/domain"
	"ledger/service"
)

var columns = []string{"amount", "category", "description", "date"}

func (h *Handler) exportCSV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeError(w, 405, methodNotAllowedMessage)
		return
	}
	values, err := h.service.ListTransactions(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=transactions.csv")
	out := csv.NewWriter(w)
	out.Write(columns)
	for _, t := range values {
		out.Write([]string{strconv.Itoa(t.Amount), t.Category, t.Description, t.Date.Format(time.DateOnly)})
	}
	out.Flush()
}

func (h *Handler) importCSV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeError(w, 405, methodNotAllowedMessage)
		return
	}
	reader := csv.NewReader(http.MaxBytesReader(w, r.Body, 1<<20))
	rows, err := reader.ReadAll()
	if err != nil || len(rows) == 0 || !slices.Equal(rows[0], columns) {
		writeError(w, 400, "expected CSV with amount,category,description,date")
		return
	}
	values := make([]domain.Transaction, 0, len(rows)-1)
	for _, row := range rows[1:] {
		amount, err := strconv.Atoi(row[0])
		if err != nil {
			amount = 0
		}
		date, _ := time.Parse(time.DateOnly, row[3])
		values = append(values, domain.Transaction{Amount: amount, Category: row[1], Description: row[2], Date: date})
	}
	result, err := h.service.ImportTransactions(r.Context(), values, service.DefaultWorkers)
	if err != nil {
		internalError(w, err)
		return
	}
	writeJSON(w, 200, result)
}
