# ADR 0003: gRPC For The Request Path

## Decision

Expose the primary request-time API over gRPC.

## Rationale

- Compact and typed contract
- Efficient unary request handling
- Strong compatibility story for gateway adapters

## Consequence

HTTP remains in the control plane only.
