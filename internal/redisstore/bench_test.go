package redisstore

import (
	"context"
	"testing"
	"time"

	"github.com/adity/gossip-guard/internal/model"
	"github.com/adity/gossip-guard/internal/policy"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func BenchmarkEvaluateFixedWindow(b *testing.B) {
	mr := miniredis.RunT(b)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	store, err := New(client, "gg:bench")
	if err != nil {
		b.Fatalf("new store: %v", err)
	}
	check := model.CheckInput{
		TenantID:  "tenant-a",
		Service:   "gateway",
		Route:     "/v1/items",
		Method:    "GET",
		Principal: "hot-user",
		Cost:      1,
		Now:       time.UnixMilli(1000),
	}
	p := policy.Policy{
		ID:        "fixed",
		Algorithm: model.AlgorithmFixedWindow,
		Limit:     1000000,
		Window:    time.Second,
		Match:     policy.Match{TenantID: "*"},
	}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		localCheck := check
		for pb.Next() {
			localCheck.Now = localCheck.Now.Add(time.Millisecond)
			if _, err := store.Evaluate(context.Background(), p, localCheck, false); err != nil {
				b.Fatalf("evaluate: %v", err)
			}
		}
	})
}

func BenchmarkEvaluateTokenBucket(b *testing.B) {
	mr := miniredis.RunT(b)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	store, err := New(client, "gg:bench")
	if err != nil {
		b.Fatalf("new store: %v", err)
	}
	check := model.CheckInput{
		TenantID:  "tenant-a",
		Service:   "gateway",
		Route:     "/v1/login",
		Method:    "POST",
		Principal: "hot-user",
		Cost:      1,
		Now:       time.UnixMilli(1000),
	}
	p := policy.Policy{
		ID:              "bucket",
		Algorithm:       model.AlgorithmTokenBucket,
		Limit:           1000,
		Burst:           2000,
		RefillPerSecond: 500,
		Match:           policy.Match{TenantID: "*"},
	}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		localCheck := check
		for pb.Next() {
			localCheck.Now = localCheck.Now.Add(time.Millisecond)
			if _, err := store.Evaluate(context.Background(), p, localCheck, false); err != nil {
				b.Fatalf("evaluate: %v", err)
			}
		}
	})
}
