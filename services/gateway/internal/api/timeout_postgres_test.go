package api

import (
	"context"
	"database/sql"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func testSQLTimeout(t *testing.T, db *sql.DB) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	index, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	cache := redis.NewClient(&redis.Options{Addr: addr, DB: index, Password: os.Getenv("REDIS_PASSWORD")})
	defer cache.Close()
	key := "report:summary:2041-01-01:2041-01-31"
	if err := cache.Del(ctx, key).Err(); err != nil {
		t.Fatal(err)
	}
	defer cache.Del(context.Background(), key)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "LOCK TABLE expenses IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	start := time.Now()
	NewHandler(testService, 350*time.Millisecond).ServeHTTP(w, httptest.NewRequest("GET", "/api/reports/summary?from=2041-01-01&to=2041-01-31", nil))
	if w.Code != 504 {
		t.Fatalf("blocked SQL: %d %s", w.Code, w.Body)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("SQL did not stop promptly")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	request(t, "GET", "/api/reports/summary?from=2041-01-01&to=2041-01-31", "", 200)
}
