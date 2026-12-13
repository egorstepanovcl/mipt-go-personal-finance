package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"ledger/domain"
)

func TestImport(t *testing.T) {
	values := make([]domain.Transaction, 100)
	for i := range values {
		values[i].Amount = i + 1
	}
	var active, peak atomic.Int64
	create := func(ctx context.Context, v domain.Transaction) (domain.Transaction, error) {
		n := active.Add(1)
		defer active.Add(-1)
		for {
			old := peak.Load()
			if n <= old || peak.CompareAndSwap(old, n) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		if v.Amount%2 == 0 {
			return v, errors.New("rejected")
		}
		return v, nil
	}
	got, err := Import(context.Background(), values, 4, create)
	if err != nil || got.Accepted != 50 || got.Rejected != 50 || len(got.Errors) != 50 {
		t.Fatalf("summary=%+v err=%v", got, err)
	}
	if peak.Load() > 4 || active.Load() != 0 {
		t.Fatal("worker limit or completion violated")
	}
	for i, e := range got.Errors {
		if e.Index != 2*i+1 {
			t.Fatalf("index=%d", e.Index)
		}
	}
}

func TestImportCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	got, err := Import(ctx, make([]domain.Transaction, 10), 1, func(ctx context.Context, v domain.Transaction) (domain.Transaction, error) {
		calls++
		if calls == 2 {
			cancel()
			return v, ctx.Err()
		}
		return v, nil
	})
	if !errors.Is(err, context.Canceled) || got.Accepted != 1 || got.Rejected != 1 || calls != 2 {
		t.Fatalf("summary=%+v calls=%d err=%v", got, calls, err)
	}
}

func TestImportEmptyAndInvalidWorkers(t *testing.T) {
	create := func(context.Context, domain.Transaction) (domain.Transaction, error) {
		t.Fatal("unexpected call")
		return domain.Transaction{}, nil
	}
	got, err := Import(context.Background(), nil, 4, create)
	if err != nil || got.Errors == nil || got.Accepted != 0 {
		t.Fatal(got, err)
	}
	for _, n := range []int{0, -1, 33} {
		if _, err := Import(context.Background(), nil, n, create); !errors.Is(err, ErrWorkers) {
			t.Fatal(err)
		}
	}
}
