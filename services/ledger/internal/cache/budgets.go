package cache

import (
	"context"
	"encoding/json"
	"github.com/redis/go-redis/v9"
	"ledger/domain"
	"ledger/service"
	"log"
	"time"
)

const BudgetsKey = "budgets:all"
const BudgetsTTL = 15 * time.Second

// Budgets caches only the public list; budget checks still read PostgreSQL.
type Budgets struct {
	service.Service
	Redis *redis.Client
}

func (s *Budgets) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if data, err := s.Redis.Get(ctx, BudgetsKey).Bytes(); err == nil {
		var values []domain.Budget
		if json.Unmarshal(data, &values) == nil && values != nil {
			log.Printf("cache hit %s", BudgetsKey)
			return values, nil
		}
	}
	log.Printf("cache miss %s", BudgetsKey)
	values, err := s.Service.ListBudgets(ctx)
	if err != nil {
		return nil, err
	}
	if values == nil {
		values = make([]domain.Budget, 0)
	}
	data, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	if err := s.Redis.Set(ctx, BudgetsKey, data, BudgetsTTL).Err(); err != nil {
		log.Printf("budget cache write failed: %v", err)
	}
	return values, nil
}
func (s *Budgets) SetBudget(ctx context.Context, b domain.Budget) error {
	if err := s.Service.SetBudget(ctx, b); err != nil {
		return err
	}
	if err := s.Redis.Del(ctx, BudgetsKey).Err(); err != nil {
		log.Printf("budget cache invalidation failed: %v", err)
	}
	return nil
}
