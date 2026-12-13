package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"ledger"
)

func request(t *testing.T, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	NewHandler(testService).ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	if w.Code != status {
		t.Fatalf("%s %s: status %d, want %d; %s", method, path, w.Code, status, w.Body)
	}
	if got := w.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if !json.Valid(w.Body.Bytes()) {
		t.Fatalf("invalid response JSON: %s", w.Body)
	}
	return w
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(w.Body.Bytes(), &value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestAPI(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func(*testing.T)
	}{
		{"ok", testRoundTrip},
		{"exceeded", testExceeded},
		{"bad_json", testBadJSON},
		{"invalid_requests", testInvalidRequests},
		{"parallel_creation", testParallelCreation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ledger.Reset()
			t.Cleanup(ledger.Reset)
			tc.run(t)
		})
	}
}

func testRoundTrip(t *testing.T) {
	for _, path := range []string{"/api/transactions", "/api/budgets"} {
		w := request(t, "GET", path, "", 200)
		if strings.TrimSpace(w.Body.String()) != "[]" {
			t.Fatalf("initial list: %s", w.Body)
		}
	}
	w := request(t, "POST", "/api/budgets", `{"category":"Food","limit":500000}`, 201)
	if got := decode[BudgetResponse](t, w); got.Category != "Food" || got.Limit != 500000 {
		t.Fatalf("budget response: %+v", got)
	}
	w = request(t, "POST", "/api/transactions", `{"amount":200000,"category":"Food","description":"Lunch","date":"2026-11-02"}`, 201)
	want := TransactionResponse{ID: 1, Amount: 200000, Category: "Food", Description: "Lunch", Date: "2026-11-02"}
	if got := decode[TransactionResponse](t, w); got != want {
		t.Fatalf("transaction response: %+v, want %+v", got, want)
	}
	request(t, "POST", "/api/transactions", `{"amount":300000,"category":"Food","date":"2026-11-02"}`, 201)
	w = request(t, "POST", "/api/transactions", `{"amount":1,"category":"Food","date":"2026-11-02"}`, 409)
	if got := decode[map[string]string](t, w); got["error"] != "budget exceeded" {
		t.Fatalf("conflict: %v", got)
	}
	w = request(t, "GET", "/api/transactions", "", 200)
	if got := decode[[]TransactionResponse](t, w); len(got) != 2 || got[0] != want || got[1].ID != 2 {
		t.Fatalf("saved transactions: %+v", got)
	}
	request(t, "POST", "/api/budgets", `{"category":"Food","limit":600000}`, 201)
	w = request(t, "GET", "/api/budgets", "", 200)
	if got := decode[[]BudgetResponse](t, w); len(got) != 1 || got[0].Limit != 600000 {
		t.Fatalf("updated budgets: %+v", got)
	}
}

func testExceeded(t *testing.T) {
	request(t, "POST", "/api/budgets", `{"category":"Food","limit":100}`, 201)
	request(t, "POST", "/api/transactions", `{"amount":60,"category":"Food","date":"2026-11-02"}`, 201)
	before := decode[[]TransactionResponse](t, request(t, "GET", "/api/transactions", "", 200))
	w := request(t, "POST", "/api/transactions", `{"amount":41,"category":"Food","date":"2026-11-02"}`, 409)
	if got := decode[map[string]string](t, w); len(got) != 1 || got["error"] != "budget exceeded" {
		t.Fatalf("unexpected error: %v", got)
	}
	after := decode[[]TransactionResponse](t, request(t, "GET", "/api/transactions", "", 200))
	if !reflect.DeepEqual(before, after) {
		t.Fatal("rejected transaction changed HTTP list")
	}
}

func testBadJSON(t *testing.T) {
	for _, resource := range []string{"budgets", "transactions"} {
		t.Run(resource, func(t *testing.T) {
			ledger.Reset()
			t.Cleanup(ledger.Reset)
			w := request(t, "POST", "/api/"+resource, `{`, 400)
			if got := decode[map[string]string](t, w); len(got) != 1 || got["error"] == "" {
				t.Fatalf("unexpected error: %v", got)
			}
		})
	}
}

func testInvalidRequests(t *testing.T) {
	request(t, "POST", "/api/budgets", `{"category":"Food","limit":500000}`, 201)
	beforeTx := len(mustTransactions(t))
	beforeBudgets := mustBudgets(t)
	for _, tc := range []struct{ path, body string }{
		{"transactions", `{"amount":0,"category":"Food","date":"2026-11-02"}`},
		{"transactions", `{"amount":-1,"category":"Food","date":"2026-11-02"}`},
		{"transactions", `{"amount":1,"category":" ","date":"2026-11-02"}`},
		{"transactions", `{"amount":1,"category":"Food","date":"2026-02-30"}`},
		{"transactions", `{"amount":1,"category":"Food"}`},
		{"transactions", `{"amount":"bad"}`},
		{"transactions", `{`},
		{"transactions", ``},
		{"transactions", `null`},
		{"transactions", `[]`},
		{"transactions", `{} {}`},
		{"budgets", `{"category":"Food","limit":0}`},
		{"budgets", `{"category":"Food","limit":-1}`},
		{"budgets", `{"category":"","limit":1}`},
		{"budgets", `{"category":"Food","limit":1} garbage`},
	} {
		w := request(t, "POST", "/api/"+tc.path, tc.body, 400)
		if got := decode[map[string]string](t, w); len(got) != 1 || got["error"] == "" {
			t.Fatalf("error response: %v", got)
		}
	}
	if len(mustTransactions(t)) != beforeTx || !reflect.DeepEqual(mustBudgets(t), beforeBudgets) {
		t.Fatal("invalid request changed storage")
	}
}

func testParallelCreation(t *testing.T) {
	request(t, "POST", "/api/budgets", `{"category":"Concurrent","limit":10}`, 201)
	var wg sync.WaitGroup
	results := make(chan *httptest.ResponseRecorder, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			NewHandler(testService).ServeHTTP(w, httptest.NewRequest("POST", "/api/transactions", strings.NewReader(`{"amount":1,"category":"Concurrent","date":"2026-11-02"}`)))
			results <- w
		}()
	}
	wg.Wait()
	close(results)
	ids := make(map[int]bool)
	for w := range results {
		checkParallelResponse(t, w, ids)
	}
	if len(ids) != 10 {
		t.Fatalf("created %d transactions, want 10", len(ids))
	}
}

func checkParallelResponse(t *testing.T, w *httptest.ResponseRecorder, ids map[int]bool) {
	t.Helper()
	if w.Code == 409 {
		return
	}
	if w.Code != 201 {
		t.Fatalf("unexpected status: %d", w.Code)
	}
	tx := decode[TransactionResponse](t, w)
	if ids[tx.ID] {
		t.Fatalf("duplicate response ID: %d", tx.ID)
	}
	ids[tx.ID] = true
}

func TestRoutingAndLogging(t *testing.T) {
	ledger.Reset()
	t.Cleanup(ledger.Reset)
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })
	request(t, "DELETE", "/api/transactions", "", 405)
	request(t, "GET", "/api/missing", "", 404)
	w := httptest.NewRecorder()
	NewHandler(testService).ServeHTTP(w, httptest.NewRequest("GET", "/ping", nil))
	if w.Code != 200 || w.Body.String() != "pong" {
		t.Fatalf("ping: %d %s", w.Code, w.Body)
	}
	for _, path := range []string{"DELETE /api/transactions ", "GET /api/missing ", "GET /ping "} {
		if !strings.Contains(logs.String(), path) {
			t.Fatalf("request missing from logs: %s", path)
		}
	}
}

func TestTransactionErrors(t *testing.T) {
	for _, tc := range []struct {
		err     error
		status  int
		message string
	}{
		{fmt.Errorf("wrapped: %w", ledger.ErrBudgetExceeded), 409, "budget exceeded"},
		{errors.New("private details"), 500, "internal server error"},
	} {
		w := httptest.NewRecorder()
		transactionError(w, tc.err)
		if w.Code != tc.status || decode[map[string]string](t, w)["error"] != tc.message {
			t.Fatalf("error mapping: %d %s", w.Code, w.Body)
		}
	}
}
