# Architecture

## Responsibility planes

### Enforcement plane

1. A gateway sends a `Check` gRPC request.
2. The service validates the request, resolves the best matching policy from the local cache, and computes the Redis key.
3. A single Lua script performs the allow or deny decision and the state mutation atomically.
4. The service returns `allowed`, `remaining`, `retry_after_ms`, `reset_at`, and policy metadata.

### Coordination plane

- Memberlist gossip tracks cluster membership.
- Each node advertises zone, region, version, config epoch, load, health, and draining state.
- Peer metadata is exposed through gRPC `ListPeers` and HTTP `/debug/peers`.
- Gossip never decides quota consumption.

### Control and observability plane

- YAML bootstrap configuration loads policies and degraded-mode behavior.
- Admin API exposes `/healthz`, `/readyz`, `/metrics`, `/debug/peers`, `/debug/policies`, `/debug/hotkeys`, and `/debug/config`.
- Prometheus metrics and Grafana dashboards provide operational visibility.

## Request lifecycle

### Strict mode

1. Request enters gRPC `Check`.
2. The server converts protobuf into a `model.CheckInput`.
3. The policy matcher selects the most specific policy.
4. The limiter invokes Redis with exactly one `EVALSHA`.
5. Lua returns a structured tuple: `allowed`, `remaining`, `retry_after_ms`, `reset_at`, `current_value`.
6. The service turns that into a typed `CheckResponse`.

### Shadow mode

- The same policy match and Lua computation are executed.
- Scripts run in simulation mode and do not mutate Redis.
- The response surfaces `shadow_would_deny` if the request would have been blocked.

## Redis semantics

### Fixed window

- Key: `gg:v1:fw:<policy-id>:<scope-hash>:<window-start>`
- Value: current consumed count in the active window
- TTL: time until window end plus one extra window for cleanup slack

### Token bucket

- Key: `gg:v1:tb:<policy-id>:<scope-hash>`
- Hash fields:
  - `tokens_milli`
  - `last_ms`
- TTL: approximately twice the time needed to refill from empty

## Consistency model

- Exact quota consumption is linearized per key at Redis script execution time.
- Policy and peer metadata are locally cached and eventually propagated.
- Gossip convergence is soft-state only and can lag without corrupting quota correctness.

## Degraded mode

- `fail_closed`: safest option, preserves no-oversell semantics by refusing requests when Redis is unavailable.
- `fail_open`: only appropriate for explicitly low-risk policies.
- `emergency_local_bucket`: bounded local token bucket that trades exact global correctness for short survival during Redis incidents. The loss of global precision is explicit and measurable.
