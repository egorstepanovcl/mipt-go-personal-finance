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
)

var database *sql.DB
var reportCache *redis.Client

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

// Initialize вызывается один раз до запуска HTTP-сервера. Ошибка не включает переход на память.
func Initialize(ctx context.Context) error {
	db, err := OpenDatabase(ctx)
	if err != nil {
		return err
	}
	index, err := strconv.Atoi(envDefault("REDIS_DB", "0"))
	if err != nil || index < 0 {
		db.Close()
		return fmt.Errorf("REDIS_DB must be a non-negative integer")
	}
	cache := redis.NewClient(&redis.Options{Addr: envDefault("REDIS_ADDR", "localhost:6379"), DB: index, Password: os.Getenv("REDIS_PASSWORD")})
	if err := cache.Ping(ctx).Err(); err != nil {
		db.Close()
		cache.Close()
		return fmt.Errorf("connect Redis: %w", err)
	}
	database, reportCache = db, cache
	memoryForTests = false
	log.Println("Ledger connected to PostgreSQL and Redis")
	return nil
}

// Close вызывается после остановки всех запросов.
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
