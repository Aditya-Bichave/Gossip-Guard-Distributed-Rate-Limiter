# Redis Lua Flow

```mermaid
sequenceDiagram
  participant G as Gateway
  participant S as Gossip-Guard
  participant R as Redis
  G->>S: Check
  S->>R: EVALSHA(keys, args)
  R-->>S: [allowed, remaining, retry_after, reset_at, current]
  S-->>G: CheckResponse
```
