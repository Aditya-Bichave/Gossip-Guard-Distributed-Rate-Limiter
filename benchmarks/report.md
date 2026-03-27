# Benchmark Report

## Executed benchmark

- Date: 2026-03-27
- Machine: 13th Gen Intel(R) Core(TM) i9-13900HX
- Cores / threads: 24 / 32
- Memory: 16.89 GB
- Go version: `go1.25.4 windows/amd64`
- Redis path: `miniredis` in-process benchmark harness
- Topology: single-process microbenchmark of the Redis evaluation layer

## Command

```bash
go test ./internal/redisstore -bench BenchmarkEvaluate -benchmem
```

## Results

| Benchmark | ns/op | allocs/op | bytes/op |
| --- | ---: | ---: | ---: |
| `BenchmarkEvaluateFixedWindow-32` | 93,351 | 846 | 198,971 |
| `BenchmarkEvaluateTokenBucket-32` | 227,938 | 885 | 211,234 |

## Interpretation

- Fixed window is materially cheaper than token bucket, which is expected because token bucket must load and update multi-field bucket state.
- These are microbenchmark numbers, not end-to-end gateway latencies.
- They are still useful for regression tracking and algorithm-to-algorithm comparison.

## Next benchmark steps

1. Run `cmd/server` against real Redis using Docker Compose.
2. Drive `cmd/loadgen` in hot and wide modes.
3. Record throughput plus p50, p95, and p99 from the gRPC layer.
4. Re-run with `cmd/chaos` pausing Redis to validate degraded-mode transitions.
