# ADR 0002: Gossip Is Soft-State Only

## Decision

Use gossip for membership, health, load, config epoch, and draining. Never use gossip to maintain exact quota consumption.

## Rationale

Eventual convergence is acceptable for peer metadata and operational hints, but not for counters where oversell matters.

## Consequence

Gossip partitions degrade introspection, not correctness.
