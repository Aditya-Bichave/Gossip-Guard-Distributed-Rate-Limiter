# Failure State Machine

```mermaid
stateDiagram-v2
  [*] --> Healthy
  Healthy --> RedisDegraded: Redis timeout / error threshold crossed
  RedisDegraded --> FailClosed: degraded policy = fail_closed
  RedisDegraded --> FailOpen: degraded policy = fail_open
  RedisDegraded --> EmergencyBucket: degraded policy = emergency_local_bucket
  FailClosed --> Healthy: Redis restored
  FailOpen --> Healthy: Redis restored
  EmergencyBucket --> Healthy: Redis restored
```
