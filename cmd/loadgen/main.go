package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	gossipguardv1 "github.com/adity/gossip-guard/api/gen/gossipguard/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	var (
		target      string
		concurrency int
		duration    time.Duration
		mode        string
	)
	flag.StringVar(&target, "target", "127.0.0.1:8081", "gRPC target")
	flag.IntVar(&concurrency, "concurrency", 32, "Number of concurrent workers")
	flag.DurationVar(&duration, "duration", 15*time.Second, "Benchmark duration")
	flag.StringVar(&mode, "mode", "hot", "Traffic shape: hot or wide")
	flag.Parse()

	conn, err := grpc.NewClient(target, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	client := gossipguardv1.NewGossipGuardClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	var allowed atomic.Int64
	var denied atomic.Int64
	var latencyMu sync.Mutex
	latencies := make([]time.Duration, 0, 1024)
	var wg sync.WaitGroup

	for workerID := range concurrency {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}

				principal := "hot-user"
				if mode == "wide" {
					principal = fmt.Sprintf("user-%d", rng.Intn(100000))
				}
				req := &gossipguardv1.CheckRequest{
					TenantId:  "tenant-a",
					Service:   "edge-gateway",
					Route:     "/v1/widgets",
					Method:    "GET",
					Principal: principal,
					Cost:      1,
				}
				start := time.Now()
				resp, err := client.Check(ctx, req)
				latencyMu.Lock()
				latencies = append(latencies, time.Since(start))
				latencyMu.Unlock()
				if err != nil {
					continue
				}
				if resp.Allowed {
					allowed.Add(1)
				} else {
					denied.Add(1)
				}
			}
		}(workerID)
	}

	wg.Wait()
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	total := allowed.Load() + denied.Load()
	if total == 0 {
		log.Fatal("no successful responses recorded")
	}

	fmt.Printf("target=%s mode=%s concurrency=%d duration=%s\n", target, mode, concurrency, duration)
	fmt.Printf("total=%d allowed=%d denied=%d qps=%.2f\n", total, allowed.Load(), denied.Load(), float64(total)/duration.Seconds())
	fmt.Printf("p50=%s p95=%s p99=%s max=%s\n",
		percentile(latencies, 0.50),
		percentile(latencies, 0.95),
		percentile(latencies, 0.99),
		latencies[len(latencies)-1],
	)
}

func percentile(values []time.Duration, p float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	index := int(float64(len(values)-1) * p)
	return values[index]
}
