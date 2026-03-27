# ADR 0005: Explicit Degraded-Mode Policy

## Decision

Degraded mode must be operator-selected and explicit.

## Rationale

Silent fail-open behavior hides correctness loss. This service surfaces degraded behavior as a first-class policy with visible metrics and health signals.
