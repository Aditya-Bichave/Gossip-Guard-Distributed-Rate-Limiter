# Interview Notes

## Why does Redis own exact correctness?

Because quota consumption must be linearized for each key. Gossip cannot provide that guarantee without oversell under lag or partitions. Redis Lua gives one atomic read-modify-write step with a deterministic result schema.

## Why use gossip at all if Redis is the source of truth?

Membership, health, draining, zone labels, and config epoch propagation are soft-state problems. Gossip handles those cheaply and keeps the hot path free of peer fan-out.

## What happens during a network partition?

If Redis is reachable, exact rate limiting still works. If gossip partitions, only coordination metadata becomes stale. If Redis becomes unreachable, the service enters the configured degraded mode and explicitly gives up some guarantees.

## How do you defend the token bucket implementation?

- It uses integer milli-tokens, not floats.
- The entire refill and consume step is atomic inside Lua.
- Each subject uses one Redis hash key with bounded TTL.
- `retry_after_ms` is computed from the deficit and refill rate, so the caller gets actionable backoff data.

## Where can oversubscription happen?

- Not in strict mode while Redis is healthy.
- It can happen only in intentionally degraded or optimized modes, and the bounds must be documented.
- Gossip alone is never allowed to infer exact remaining quota.

## Resume bullets

- Built a distributed rate limiter in Go with atomic Redis Lua enforcement, gRPC request path, and gossip-based peer coordination for API gateway environments.
- Implemented fixed-window and token-bucket algorithms with weighted requests, shadow mode, explicit degraded-mode controls, and hot-key diagnostics.
- Added Prometheus/Grafana observability, load-generation tooling, chaos helpers, and senior-level architecture docs/ADRs for correctness and failure analysis.
