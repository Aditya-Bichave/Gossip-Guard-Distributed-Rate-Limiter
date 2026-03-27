package redisstore

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestFixedWindowAtomicity(t *testing.T) {
	t.Parallel()

	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	store, err := New(client, "gg:v1")
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Warm(context.Background()); err != nil {
		t.Fatalf("warm store: %v", err)
	}

	p := policy.Policy{
		ID:        "fixed",
		Algorithm: model.AlgorithmFixedWindow,
		Limit:     5,
		Window:    time.Second,
		Match:     policy.Match{TenantID: "*"},
	}
	in := model.CheckInput{
		TenantID:  "tenant-a",
		Principal: "user-1",
		Route:     "/v1/items",
		Method:    "GET",
		Cost:      1,
		Now:       time.UnixMilli(1000).UTC(),
	}

	var allowed atomic.Int64
	var denied atomic.Int64
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, evalErr := store.Evaluate(context.Background(), p, in, false)
			if evalErr != nil {
				t.Errorf("evaluate: %v", evalErr)
				return
			}
			if result.Allowed {
				allowed.Add(1)
				return
			}
			denied.Add(1)
		}()
	}
	wg.Wait()

	if allowed.Load() != 5 {
		t.Fatalf("expected 5 allowed requests, got %d", allowed.Load())
	}
	if denied.Load() != 15 {
		t.Fatalf("expected 15 denied requests, got %d", denied.Load())
	}
}

func TestTokenBucketRefill(t *testing.T) {
	t.Parallel()

	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	store, err := New(client, "gg:v1")
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	p := policy.Policy{
		ID:              "bucket",
		Algorithm:       model.AlgorithmTokenBucket,
		Limit:           2,
		Burst:           4,
		RefillPerSecond: 2,
		Match:           policy.Match{TenantID: "*"},
	}
	in := model.CheckInput{
		TenantID:  "tenant-a",
		Principal: "user-1",
		Route:     "/v1/login",
		Method:    "POST",
		Cost:      4,
		Now:       time.UnixMilli(1000).UTC(),
	}

	result, err := store.Evaluate(context.Background(), p, in, false)
	if err != nil {
		t.Fatalf("evaluate first: %v", err)
	}
	if !result.Allowed || result.Remaining != 0 {
		t.Fatalf("expected initial burst to be allowed, got %+v", result)
	}

	in.Cost = 1
	in.Now = time.UnixMilli(1250).UTC()
	result, err = store.Evaluate(context.Background(), p, in, false)
	if err != nil {
		t.Fatalf("evaluate second: %v", err)
	}
	if result.Allowed {
		t.Fatal("expected request before refill to be denied")
	}

	in.Now = time.UnixMilli(1500).UTC()
	result, err = store.Evaluate(context.Background(), p, in, false)
	if err != nil {
		t.Fatalf("evaluate third: %v", err)
	}
	if !result.Allowed {
		t.Fatal("expected request after refill to be allowed")
	}
}
