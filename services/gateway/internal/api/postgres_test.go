package api

import (
	"context"
	"database/sql"
	"fmt"
	"ledger"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"
)

// Запускается только явно, создаёт и удаляет собственную PostgreSQL-схему.
func TestPostgresAndRedis(t *testing.T) {
	if os.Getenv("RUN_DATABASE_TESTS") != "1" {
		t.Skip("set RUN_DATABASE_TESTS=1 with PostgreSQL and Redis running")
	}
	ctx := context.Background()
	isolated := prepareDatabase(t, ctx)
	testService = openService(t, ctx)
	t.Cleanup(func() { testService = ledger.CompatibilityService{} })
	testSQLRoundTrip(t, ctx, isolated)
	testReportCache(t, ctx)
	testParallelCreation(t)
	testSQLTimeout(t, isolated)
	testBulk(t)
	testRollback(t, isolated)
}

func prepareDatabase(t *testing.T, ctx context.Context) *sql.DB {
	t.Helper()
	db, err := ledger.OpenDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	schema := fmt.Sprintf("hw7_%d", time.Now().UnixNano())
	if _, err = db.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	u, err := url.Parse(ledger.DatabaseURL())
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	t.Setenv("DATABASE_URL", u.String())
	isolated, err := ledger.OpenDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { isolated.Close() })
	if err := goose.SetDialect("postgres"); err != nil {
		t.Fatal(err)
	}
	if err := goose.Up(isolated, "../../../ledger/migrations"); err != nil {
		t.Fatal(err)
	}
	return isolated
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
	// Remove the cached list before checking a failed database read.
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	index, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	cache := redis.NewClient(&redis.Options{Addr: addr, DB: index, Password: os.Getenv("REDIS_PASSWORD")})
	defer cache.Close()
	if err := cache.Del(context.Background(), "budgets:all").Err(); err != nil {
		t.Fatal(err)
	}
	if err := goose.Down(isolated, "../../../ledger/migrations"); err != nil {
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

func testReportCache(t *testing.T, ctx context.Context) {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	index, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	cache := redis.NewClient(&redis.Options{Addr: addr, DB: index, Password: os.Getenv("REDIS_PASSWORD")})
	defer cache.Close()
	key := "report:summary:2040-01-01:2040-01-31"
	if err := cache.Del(ctx, key).Err(); err != nil {
		t.Fatal(err)
	}
	defer cache.Del(ctx, key)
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
