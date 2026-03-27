# Benchmark Methodology

## Goals

- Measure the Lua-backed Redis evaluation path in isolation.
- Measure end-to-end unary gRPC `Check` latency under hot and wide key distributions.
- Observe degraded behavior and gossip convergence separately from the steady-state hot path.

## Scenarios

1. Single-node strict mode
2. Three-node strict mode
3. Hot-key distribution
4. Wide-key distribution
5. Redis interruption or pause
6. Gossip churn with node restarts

## Tools

- `go test ./internal/redisstore -bench BenchmarkEvaluate -benchmem`
- `go run ./cmd/loadgen --target 127.0.0.1:8081 --concurrency 64 --duration 30s --mode hot`
- `go run ./cmd/loadgen --target 127.0.0.1:8081 --concurrency 64 --duration 30s --mode wide`
- `go run ./cmd/chaos --service redis --action pause`

## Caveats

- Microbenchmarks isolate script overhead and client path, but they do not capture network latency to an external Redis deployment.
- End-to-end results should always report hardware, Go version, Redis version, topology, and concurrency.
- Hot-key scenarios should be evaluated separately from wide-key scenarios because their bottlenecks differ materially.
