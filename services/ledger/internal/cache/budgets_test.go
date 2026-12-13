package cache

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"ledger/domain"
	"ledger/service"
)

type source struct {
	service.Service
	reads int
	limit int
}

func (s *source) ListBudgets(context.Context) ([]domain.Budget, error) {
	s.reads++
	return []domain.Budget{{Category: "Food", Limit: s.limit}}, nil
}

func (s *source) SetBudget(_ context.Context, b domain.Budget) error { s.limit = b.Limit; return nil }
func TestBudgetsRedis(t *testing.T) {
	if os.Getenv("RUN_DATABASE_TESTS") != "1" {
		t.Skip("requires isolated Redis; uses database 15")
	}
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	r := redis.NewClient(&redis.Options{Addr: addr, DB: 15, Password: os.Getenv("REDIS_PASSWORD")})
	defer r.Close()
	ctx := context.Background()
	if err := r.Del(ctx, BudgetsKey).Err(); err != nil {
		t.Fatal(err)
	}
	defer r.Del(ctx, BudgetsKey)
	base := &source{limit: 100}
	s := &Budgets{Service: base, Redis: r}
	for i := 0; i < 2; i++ {
		v, e := s.ListBudgets(ctx)
		if e != nil || len(v) != 1 || v[0].Limit != 100 {
			t.Fatal(v, e)
		}
	}
	if base.reads != 1 {
		t.Fatal("cache hit read source")
	}
	ttl, e := r.TTL(ctx, BudgetsKey).Result()
	if e != nil || ttl <= 0 || ttl > BudgetsTTL {
		t.Fatal(ttl, e)
	}
	if e := s.SetBudget(ctx, domain.Budget{Category: "Food", Limit: 200}); e != nil {
		t.Fatal(e)
	}
	if n := r.Exists(ctx, BudgetsKey).Val(); n != 0 {
		t.Fatal("cache not invalidated")
	}
	v, e := s.ListBudgets(ctx)
	if e != nil || v[0].Limit != 200 {
		t.Fatal(v, e)
	}
	if e := r.PExpire(ctx, BudgetsKey, time.Millisecond).Err(); e != nil {
		t.Fatal(e)
	}
	time.Sleep(10 * time.Millisecond)
	if _, e := s.ListBudgets(ctx); e != nil {
		t.Fatal(e)
	}
	if base.reads != 3 {
		t.Fatal("expired value used", base.reads)
	}
	if e := r.Set(ctx, BudgetsKey, "broken", BudgetsTTL).Err(); e != nil {
		t.Fatal(e)
	}
	if _, e := s.ListBudgets(ctx); e != nil {
		t.Fatal(e)
	}
	if base.reads != 4 {
		t.Fatal("corrupt cache not replaced")
	}
}
