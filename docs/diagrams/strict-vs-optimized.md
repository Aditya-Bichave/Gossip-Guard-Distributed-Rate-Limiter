# Strict Vs Optimized

```mermaid
flowchart TD
  A["Incoming request"] --> B{"Mode"}
  B -->|"Strict"| C["Redis Lua for every request"]
  B -->|"Optimized"| D["Reserved for bounded lease path"]
  C --> E["Exact allow / deny"]
  D --> F["Documented local fast path with explicit debt or lease bound"]
```
