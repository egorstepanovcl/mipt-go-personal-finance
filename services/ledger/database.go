package ledger

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"

	"ledger/internal/cache"
	"ledger/internal/repository/pg"
)

var database *sql.DB
var reportCache *cache.Cache

func envDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func DatabaseURL() string {
	if value := os.Getenv("DATABASE_URL"); value != "" {
		return value
	}
	u := url.URL{Scheme: "postgres", User: url.UserPassword(envDefault("DB_USER", "postgres"), envDefault("DB_PASS", "postgres")), Host: net.JoinHostPort(envDefault("DB_HOST", "localhost"), envDefault("DB_PORT", "5432")), Path: envDefault("DB_NAME", "cashapp")}
	q := u.Query()
	q.Set("sslmode", "disable")
	u.RawQuery = q.Encode()
	return u.String()
}

func OpenDatabase(ctx context.Context) (*sql.DB, error) {
	db, err := sql.Open("pgx", DatabaseURL())
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect PostgreSQL: %w", err)
	}
	return db, nil
}

func Initialize(ctx context.Context) error {
	db, err := OpenDatabase(ctx)
	if err != nil {
		return err
	}
	database, reportCache = db, openCache(ctx, db, cache.NewMetrics())
	memoryForTests = false
	return nil
}

func openCache(ctx context.Context, db *sql.DB, metrics *cache.Metrics) *cache.Cache {
	index, err := strconv.Atoi(envDefault("REDIS_DB", "0"))
	timeout, parseErr := time.ParseDuration(envDefault("REDIS_TIMEOUT", "100ms"))
	if err != nil || index < 0 || parseErr != nil || timeout <= 0 {
		log.Print("Invalid REDIS_DB or REDIS_TIMEOUT, cache disabled")
		return nil
	}
	opts := &redis.Options{Addr: envDefault("REDIS_ADDR", "localhost:6379"), DB: index, Password: os.Getenv("REDIS_PASSWORD")}
	return cache.New(ctx, opts, timeout, pg.New(db), metrics)
}

func Close() {
	memoryForTests = false
	if reportCache != nil {
		reportCache.Close()
		reportCache = nil
	}
	if database != nil {
		database.Close()
		database = nil
	}
}
