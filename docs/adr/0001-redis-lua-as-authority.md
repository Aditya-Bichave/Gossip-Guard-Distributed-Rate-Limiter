# ADR 0001: Redis Lua As The Exact Authority

## Decision

Use Redis Lua scripts as the exact authority for distributed allow or deny decisions.

## Rationale

- One round trip per check
- Atomic read-modify-write semantics
- Deterministic and inspectable script behavior
- Better fit than client-side multi-round-trip logic

## Consequence

Redis is on the hot path and must be treated as critical infrastructure.
