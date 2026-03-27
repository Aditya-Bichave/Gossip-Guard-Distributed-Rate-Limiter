# Rate-Limiting Algorithms

## Fixed window

### Why it exists

- Fast and easy to reason about
- One key per active window
- Strong fit for coarse gateway quotas such as requests per minute

### Caveat

- It permits burstiness at the boundary between adjacent windows. That is documented rather than hidden.

## Token bucket

### Why it is the primary advanced algorithm

- It supports burst allowance without the sharp edge effects of fixed windows.
- It maps well to API gateway traffic, especially for login, write, or abuse-sensitive routes.
- It stays bounded in Redis memory because each tracked subject uses one hash key rather than a growing event log.

### Implementation notes

- State uses integer milli-tokens to avoid floating-point drift in Lua.
- Refill is computed from `elapsed_ms * refill_per_sec`.
- The script returns both remaining tokens and retry timing metadata.

## Weighted requests

- Both algorithms accept `cost > 1`.
- Fixed window uses `INCRBY`.
- Token bucket subtracts `cost * 1000` milli-tokens atomically.

## Why not a naive sliding request log

- Per-request logs increase Redis memory and CPU under skew.
- API gateway traffic often contains hot keys, which makes log-based designs expensive.
- Token bucket offers smoother burst handling with bounded storage.
