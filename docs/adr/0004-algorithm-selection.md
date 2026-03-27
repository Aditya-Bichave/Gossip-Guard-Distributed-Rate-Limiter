# ADR 0004: Fixed Window Plus Token Bucket

## Decision

Ship fixed window as the baseline algorithm and token bucket as the advanced default for smoother traffic.

## Rationale

Fixed window is simple and fast. Token bucket gives better burst control without unbounded memory or per-request logs.
