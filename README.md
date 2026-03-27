# Gossip-Guard

[![CI](https://github.com/Aditya-Bichave/Gossip-Guard-Distributed-Rate-Limiter/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Aditya-Bichave/Gossip-Guard-Distributed-Rate-Limiter/actions/workflows/ci.yml)

Distributed Rate Limiter | Go, Redis, gRPC, Gossip Protocol

Gossip-Guard is a production-style distributed rate limiter for API gateway and edge proxy environments. The exact allow or deny decision is always made by Redis through atomic Lua scripts. Gossip is deliberately limited to soft-state coordination such as peer discovery, health, config epoch visibility, and drain signaling.

## Why this architecture

- Redis Lua is the exact authority for quota consumption, so correctness does not depend on gossip convergence.
- gRPC keeps the request path compact and low overhead for gateway integrations.
- Memberlist gossip gives cheap membership and soft-state exchange without pretending to solve exact distributed accounting.
- Strict mode is the default and every check performs one atomic Redis script execution.
- Degraded mode is explicit and configurable: fail closed, fail open for low-risk policies, or bounded local emergency token buckets.

## Repository layout

- `cmd/server`: main gRPC and admin server
- `cmd/loadgen`: concurrent gRPC load generator with p50/p95/p99 output
- `cmd/chaos`: Docker Compose chaos helper for Redis or node stop/start/pause actions
- `cmd/admin`: simple admin API CLI
- `api/proto`: protobuf contract
- `internal/redisstore`: Redis client, script loading, and Lua-backed evaluation
- `internal/limiter`: enforcement engine and degraded-mode handling
- `internal/gossip`: memberlist integration and peer metadata
- `internal/adminapi`: health, metrics, peers, policies, config, and hot-key endpoints
- `docs`: architecture, ADRs, algorithms, failure modes, benchmark notes, and interview prep

## Quick start

### Local Go run

```bash
go test ./...
go run ./cmd/server --config configs/dev.yaml
```

### Local Docker stack

```bash
docker compose up -d --build
docker compose ps
```

Endpoints:

- gRPC node A: `127.0.0.1:8081`
- Admin node A: `http://127.0.0.1:8080`
- Prometheus: `http://127.0.0.1:9090`
- Grafana: `http://127.0.0.1:3000` (`admin` / `admin`)

## Development

Use `main` as the default branch for ongoing work and open pull requests against it.

Core local validation:

```bash
go vet ./...
go test ./...
```

Generated protobuf Go files under `api/gen` are committed in this repository and should remain checked in alongside their source `.proto` changes.

## gRPC API

Primary RPCs:

- `Check`
- `CheckBatch`
- `GetPolicy`
- `ListPeers`
- `Health`

Example load run:

```bash
go run ./cmd/loadgen --target 127.0.0.1:8081 --concurrency 64 --duration 30s --mode hot
```

## Current feature set

- Strict distributed mode backed by Redis Lua
- Fixed window and token bucket algorithms
- Weighted requests
- Shadow or dry-run evaluation without state mutation
- Gossip membership and peer metadata
- Admin HTTP API and Prometheus metrics
- Emergency degraded mode with bounded local token buckets
- Unit, integration-style, concurrency, and gossip convergence tests
- Docker Compose stack with Redis, three nodes, Prometheus, and Grafana

## Failure model summary

- Redis unavailable: strict mode does not silently allow. The service follows the configured degraded policy.
- Gossip partition: exact quota correctness remains intact because Redis is the authority. Only peer visibility becomes stale.
- Node restart: Redis state survives process restarts; local caches and emergency buckets do not.
- Mixed-version rollout: peer metadata exposes version and config epoch; strict enforcement still terminates in Redis scripts.

## Benchmarks

Microbenchmarks for the Redis evaluation layer live in [`internal/redisstore/bench_test.go`](/C:/Aditya/Projects/resume%20Projects/Gossip-Guard%E2%80%93%20Distributed%20Rate%20Limiter/internal/redisstore/bench_test.go). A benchmark report template and methodology are in [`benchmarks/report.md`](/C:/Aditya/Projects/resume%20Projects/Gossip-Guard%E2%80%93%20Distributed%20Rate%20Limiter/benchmarks/report.md) and [`docs/benchmark-methodology.md`](/C:/Aditya/Projects/resume%20Projects/Gossip-Guard%E2%80%93%20Distributed%20Rate%20Limiter/docs/benchmark-methodology.md).

Measured microbenchmark snapshot on 2026-03-27:

- Fixed window eval: `93,351 ns/op`, `198,971 B/op`, `846 allocs/op`
- Token bucket eval: `227,938 ns/op`, `211,234 B/op`, `885 allocs/op`

Run:

```bash
go test ./internal/redisstore -bench BenchmarkEvaluate -benchmem
```

## Docs

- [Architecture](/C:/Aditya/Projects/resume%20Projects/Gossip-Guard%E2%80%93%20Distributed%20Rate%20Limiter/docs/architecture.md)
- [Rate Limiting Algorithms](/C:/Aditya/Projects/resume%20Projects/Gossip-Guard%E2%80%93%20Distributed%20Rate%20Limiter/docs/rate-limiting-algorithms.md)
- [Failure Modes](/C:/Aditya/Projects/resume%20Projects/Gossip-Guard%E2%80%93%20Distributed%20Rate%20Limiter/docs/failure-modes.md)
- [Interview Notes](/C:/Aditya/Projects/resume%20Projects/Gossip-Guard%E2%80%93%20Distributed%20Rate%20Limiter/docs/interview-notes.md)
