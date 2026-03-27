# Request Flow

```mermaid
flowchart LR
  A["Gateway / Proxy"] --> B["gRPC Check"]
  B --> C["Policy Matcher"]
  C --> D["Redis Key Builder"]
  D --> E["Redis EVALSHA (Lua)"]
  E --> F["Decision + Metadata"]
  F --> A
```
