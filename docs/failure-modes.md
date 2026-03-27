# Failure Modes

## Redis unavailable

- Strict mode guarantee lost: exact global enforcement cannot continue.
- Default safe action: fail closed.
- Optional action: bounded local emergency bucket or fail open for low-risk policies only.
- Detection:
  - `/healthz` and `Health` show Redis failure
  - `gossip_guard_redis_eval_errors_total` increases
  - `gossip_guard_degraded_mode_active` flips to `1`

## Redis slow or high latency

- Request latency rises directly because strict mode waits on Redis.
- Operators should keep aggressive request timeouts and watch p99 growth.
- Once latency exceeds the configured threshold, the node should be considered degraded and may shed traffic depending on policy.

## Gossip partition

- Peer lists become stale.
- Config epoch and drain metadata converge slowly or not at all across the split.
- Exact quota correctness remains intact because Redis still authoritatively serializes consumption.

## Config source unavailable

- Nodes continue running with the last successfully loaded policy set.
- The visible config epoch lets operators verify which nodes are stale.

## Node restart

- Local policy cache is rebuilt from config at startup.
- Redis-backed quotas survive because they live outside process memory.
- Local emergency buckets and hot-key observations are intentionally ephemeral.

## Mixed-version rollout

- Peer metadata exposes code version and config epoch.
- New nodes should remain backward compatible at the protobuf and script interface boundary.
- Exact check correctness remains anchored to Redis and policy shape, not peer agreement.

## Hot-key abuse

- Redis becomes the natural serialization point for a hot key.
- This avoids oversell but can increase latency.
- Operators should watch hot-key diagnostics and per-policy denial rates.
