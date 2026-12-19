package api

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"ledger"
)

func TestPostgresAndRedis(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test requires Docker")
	}
	ctx := context.Background()
	pg, err := tc.Run(ctx, "postgres:18.7-alpine",
		tc.WithEnv(map[string]string{"POSTGRES_PASSWORD": "test"}),
		tc.WithExposedPorts("5432/tcp"),
		tc.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2)),
	)
	tc.CleanupContainer(t, pg)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := pg.Endpoint(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("DATABASE_URL", "postgres://postgres:test@"+endpoint+"/postgres?sslmode=disable")
	db, err := ledger.OpenDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(db, "../../../ledger/migrations"); err != nil {
		t.Fatal(err)
	}

	container, err := tc.Run(ctx, "redis:8.10.2-alpine",
		tc.WithExposedPorts("6379/tcp"),
		tc.WithWaitStrategy(wait.ForLog("Ready to accept connections")),
	)
	tc.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	addr, err := container.Endpoint(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REDIS_ADDR", addr)
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("REDIS_DB", "0")
	t.Setenv("REDIS_TIMEOUT", "100ms")
	client := redis.NewClient(&redis.Options{Addr: addr})
	defer client.Close()
	testService = openService(t, ctx)
	defer func() { testService = ledger.CompatibilityService{} }()
	testSQLRoundTrip(t, ctx, db)
	testReportCache(t, ctx, client, db)
	testCacheFailures(t, ctx, client, db)
	testParallelCreation(t)
	testSQLTimeout(t, db)
	testBulk(t)
	testRollback(t, db)
}

func testSQLRoundTrip(t *testing.T, ctx context.Context, isolated *sql.DB) {
	t.Helper()
	request(t, "POST", "/api/budgets", `{"category":"Food","limit":10000}`, 201)
	w := request(t, "POST", "/api/transactions", `{"amount":2501,"category":"Food","date":"2040-01-01"}`, 201)
	created := decode[TransactionResponse](t, w)
	if created.ID == 0 || created.Amount != 2501 {
		t.Fatalf("created: %+v", created)
	}
	request(t, "POST", "/api/transactions", `{"amount":7500,"category":"Food","date":"2040-01-01"}`, 409)
	var count int
	var amount string
	if err := isolated.QueryRow("SELECT count(*),MAX(amount)::text FROM expenses").Scan(&count, &amount); err != nil {
		t.Fatal(err)
	}
	if count != 1 || amount != "25.01" {
		t.Fatalf("SQL count=%d amount=%s", count, amount)
	}
	ledger.Close()
	testService = openService(t, ctx)
	list := decode[[]TransactionResponse](t, request(t, "GET", "/api/transactions", "", 200))
	if len(list) != 1 || list[0] != created {
		t.Fatalf("after reconnect: %+v", list)
	}
	request(t, "POST", "/api/budgets", `{"category":"Food","limit":20000}`, 201)
	budgets := decode[[]BudgetResponse](t, request(t, "GET", "/api/budgets", "", 200))
	if len(budgets) != 1 || budgets[0].Limit != 20000 {
		t.Fatalf("upsert: %+v", budgets)
	}
	// Новая запись без бюджета разрешена; порядок определяется датой, а не вставкой.
	w = request(t, "POST", "/api/transactions", `{"amount":1,"category":"Other","date":"2039-12-31"}`, 201)
	older := decode[TransactionResponse](t, w)
	list = decode[[]TransactionResponse](t, request(t, "GET", "/api/transactions", "", 200))
	if len(list) != 2 || list[0] != created || list[1] != older {
		t.Fatalf("sort order: %+v", list)
	}
}

func testRollback(t *testing.T, isolated *sql.DB) {
	t.Helper()
	if err := goose.DownTo(isolated, "../../../ledger/migrations", 0); err != nil {
		t.Fatal(err)
	}
	var tableExists bool
	if err := isolated.QueryRow("SELECT to_regclass('expenses') IS NOT NULL").Scan(&tableExists); err != nil {
		t.Fatal(err)
	}
	if tableExists {
		t.Fatal("down migration did not remove expenses")
	}
	// Ошибки чтения из БД должны стать JSON 500, а не пустым успешным списком.
	request(t, "GET", "/api/transactions", "", 500)
	request(t, "GET", "/api/budgets", "", 500)
}

func version(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	var v int64
	if err := db.QueryRow("SELECT version FROM cache_versions WHERE name=$1", name).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func testReportCache(t *testing.T, ctx context.Context, cache *redis.Client, db *sql.DB) {
	t.Helper()
	key := fmt.Sprintf("report:summary:v%d:2040-01-01:2040-01-31", version(t, db, "reports"))
	path := "/api/reports/summary?from=2040-01-01&to=2040-01-31"
	first := decode[ledger.ReportSummary](t, request(t, "GET", path, "", 200))
	second := decode[ledger.ReportSummary](t, request(t, "GET", path, "", 200))
	if first.Total != 2501 || !reflect.DeepEqual(first, second) {
		t.Fatalf("reports: %+v %+v", first, second)
	}
	ttl, err := cache.TTL(ctx, key).Result()
	if err != nil || ttl <= 0 || ttl > 30*time.Second {
		t.Fatalf("TTL=%v err=%v", ttl, err)
	}
	if err := cache.PExpire(ctx, key, time.Millisecond).Err(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if exists, err := cache.Exists(ctx, key).Result(); err != nil || exists != 0 {
		t.Fatalf("expired key still exists: %d %v", exists, err)
	}
	request(t, "GET", path, "", 200)
	request(t, "GET", "/api/reports/summary?from=bad&to=2040-01-31", "", 400)
}

func openService(t *testing.T, ctx context.Context) ledger.Service {
	t.Helper()
	s, closeFn, err := ledger.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeFn)
	return s
}
