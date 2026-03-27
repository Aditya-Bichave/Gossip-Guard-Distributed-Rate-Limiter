# Peer Membership

```mermaid
flowchart LR
  A["Node A"] <-->|"memberlist gossip"| B["Node B"]
  B <-->|"memberlist gossip"| C["Node C"]
  C <-->|"memberlist gossip"| A["Node A"]
  A --> D["/debug/peers"]
  B --> D
  C --> D
```
