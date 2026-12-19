package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"ledger"
)

func testCacheFailures(t *testing.T, ctx context.Context, client *redis.Client, db *sql.DB) {
	t.Helper()
	metrics := ledger.NewMetrics()
	reader, closeFn, err := ledger.NewWithMetrics(ctx, metrics)
	if err != nil {
		t.Fatal(err)
	}
	defer closeFn()
	writer := testService
	testService = reader
	defer func() { testService = writer }()
	check := func(line string) {
		t.Helper()
		w := httptest.NewRecorder()
		metrics.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
		if !strings.Contains(w.Body.String(), line+"\n") {
			t.Fatalf("missing %s in %s", line, w.Body.String())
		}
	}
	command := func(args ...any) {
		t.Helper()
		if err := client.Do(ctx, args...).Err(); err != nil {
			t.Fatal(err)
		}
	}
	budgets := func(limit int) {
		t.Helper()
		list := decode[[]BudgetResponse](t, request(t, "GET", "/api/budgets", "", 200))
		if len(list) != 1 || list[0].Limit != limit {
			t.Fatalf("budgets: %+v", list)
		}
	}
	report := func(want int64) ledger.ReportSummary {
		t.Helper()
		v := decode[ledger.ReportSummary](t, request(t, "GET", "/api/reports/summary?from=2040-01-01&to=2040-01-31", "", 200))
		if v.Total != want {
			t.Fatalf("report: %+v", v)
		}
		return v
	}
	oldKey := fmt.Sprintf("budgets:all:v%d", version(t, db, "budgets"))
	command("DEL", oldKey)
	budgets(20000)
	budgets(20000)
	check(`ledger_cache_requests_total{cache="budgets",result="miss"} 1`)
	check(`ledger_cache_requests_total{cache="budgets",result="hit"} 1`)
	if ttl, err := client.PTTL(ctx, oldKey).Result(); err != nil || ttl <= 0 || ttl > 15*time.Second {
		t.Fatal(ttl, err)
	}
	command("PEXPIRE", oldKey, 1)
	time.Sleep(15 * time.Millisecond)
	budgets(20000)
	check(`ledger_cache_requests_total{cache="budgets",result="miss"} 2`)
	command("SET", oldKey, "broken")
	budgets(20000)
	check(`ledger_cache_errors_total{cache="budgets",operation="read"} 1`)
	report(2501)
	check(`ledger_cache_requests_total{cache="reports",result="hit"} 1`)
	_, err = writer.CreateTransaction(ctx, ledger.Transaction{Amount: 2499, Category: "Food", Date: time.Date(2040, 1, 1, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	report(5000)
	report(5000)
	check(`ledger_cache_requests_total{cache="reports",result="miss"} 1`)
	if err := writer.SetBudget(ctx, ledger.Budget{Category: "Food", Limit: 10000}); err != nil {
		t.Fatal(err)
	}
	if n, err := client.Exists(ctx, oldKey).Result(); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	// Запоздавший SET от старого читателя не должен подменить новый лимит.
	command("SET", oldKey, `[{"category":"Food","limit":20000}]`)
	budgets(10000)
	v := report(5000)
	if len(v.Categories) != 1 || v.Categories[0].BudgetPercent == nil || *v.Categories[0].BudgetPercent != 50 {
		t.Fatal(v)
	}
	command("ACL", "SETUSER", "default", "-set", "-del")
	request(t, "POST", "/api/budgets", `{"category":"Food","limit":15000}`, 201)
	budgets(15000)
	report(5000)
	command("ACL", "SETUSER", "default", "+set", "+del")
	check(`ledger_cache_errors_total{cache="budgets",operation="invalidate"} 1`)
	check(`ledger_cache_errors_total{cache="budgets",operation="write"} 1`)
	check(`ledger_cache_errors_total{cache="reports",operation="write"} 1`)

	command("CLIENT", "PAUSE", 3000, "ALL")
	start := time.Now()
	budgets(15000)
	report(5000)
	if elapsed := time.Since(start); elapsed >= time.Second {
		t.Fatalf("Redis stalled HTTP requests: %s", elapsed)
	}
	check(`ledger_cache_errors_total{cache="reports",operation="read"} 1`)
	check(`ledger_cache_errors_total{cache="budgets",operation="read"} 2`)
	command("CLIENT", "UNPAUSE")
	budgets(15000)
	budgets(15000)
	check(`ledger_cache_requests_total{cache="budgets",result="hit"} 2`)

	testVersionRollback(t, ctx, reader, db)
	check(`ledger_cache_errors_total{cache="reports",operation="invalidate"} 1`)

	t.Run("unavailable", func(t *testing.T) {
		t.Setenv("REDIS_ADDR", "127.0.0.1:0")
		testService = openService(t, ctx)
		defer func() { testService = reader }()
		request(t, "GET", "/api/budgets", "", 200)
		request(t, "GET", "/api/reports/summary?from=2040-01-01&to=2040-01-31", "", 200)
		request(t, "POST", "/api/budgets", `{"category":"Food","limit":20000}`, 201)
	})
	budgets(20000)
}

func testVersionRollback(t *testing.T, ctx context.Context, s ledger.Service, db *sql.DB) {
	t.Helper()
	var v int64
	if err := db.QueryRow("DELETE FROM cache_versions WHERE name='reports' RETURNING version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	expense := ledger.Transaction{Amount: 1, Category: "Food", Date: time.Date(2040, 1, 1, 0, 0, 0, 0, time.UTC)}
	if _, err := s.CreateTransaction(ctx, expense); err == nil {
		t.Fatal("expected version update to fail")
	}
	r, err := s.GetReportSummary(ctx, "2040-01-01", "2040-01-31")
	if err != nil || r.Total != 5000 {
		t.Fatalf("failed transaction changed report: %+v, %v", r, err)
	}
	if _, err := db.Exec("INSERT INTO cache_versions (name,version) VALUES ('reports',$1)", v); err != nil {
		t.Fatal(err)
	}
}
