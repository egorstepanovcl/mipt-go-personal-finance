package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ledger"
	"ledger/service"
)

type canceledBulkService struct{ ledger.Service }

func (canceledBulkService) ImportTransactions(ctx context.Context, _ []ledger.Transaction, _ int) (service.ImportSummary, error) {
	<-ctx.Done()
	return service.ImportSummary{Accepted: 1}, ctx.Err()
}

func TestBulkTimeout(t *testing.T) {
	handler := NewHandler(canceledBulkService{}, time.Millisecond)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/api/transactions/bulk", strings.NewReader(`[]`)))
	if w.Code != 504 || !strings.Contains(w.Body.String(), "request timed out or canceled") {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestBulk(t *testing.T) { ledger.Reset(); t.Cleanup(ledger.Reset); testBulk(t) }
func testBulk(t *testing.T) {
	t.Helper()
	request(t, "POST", "/api/budgets", `{"category":"Bulk","limit":100}`, 201)
	w := request(t, "POST", "/api/transactions/bulk?workers=4", `[{"amount":60,"category":"Bulk","date":"2026-12-07"},{"amount":60,"category":"Bulk","date":"2026-12-07"},{"amount":0,"category":"Bulk","date":"2026-12-07"},{"amount":1,"category":"Bulk","date":"bad"}]`, 200)
	got := decode[service.ImportSummary](t, w)
	if got.Accepted != 1 || got.Rejected != 3 || len(got.Errors) != 3 {
		t.Fatalf("summary: %+v", got)
	}
	if got.Errors[1].Index != 2 || got.Errors[2].Index != 3 {
		t.Fatalf("indices: %+v", got.Errors)
	}
	list := decode[[]TransactionResponse](t, request(t, "GET", "/api/transactions", "", 200))
	count := 0
	for _, v := range list {
		if v.Category == "Bulk" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("saved %d", count)
	}
	request(t, "POST", "/api/transactions/bulk?workers=0", `[]`, 400)
	request(t, "POST", "/api/transactions/bulk?workers=33", `[]`, 400)
	request(t, "POST", "/api/transactions/bulk", `null`, 400)
	request(t, "POST", "/api/transactions/bulk", `{}`, 400)
	request(t, "POST", "/api/transactions/bulk", `[`, 400)
	empty := decode[service.ImportSummary](t, request(t, "POST", "/api/transactions/bulk", `[]`, 200))
	if empty.Accepted != 0 || empty.Rejected != 0 || empty.Errors == nil {
		t.Fatal(empty)
	}
}
