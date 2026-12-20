# Databases — 01: Replication, Partitioning & Sharding

| Technique | Solves | Trade-Offs |
| --- | --- | --- |
| **Read Replicas** | Read-heavy load & high availability | Replication lag (eventual consistency on reads) |
| **Vertical Partitioning** | Wide tables / separating hot vs cold columns | Extra joins across split tables |
| **Horizontal Sharding** | Write throughput & huge datasets | Cross-shard joins, resharding complexity, distributed txns |
| **Indexing (B-Tree / GIN / Hash)** | Fast filtered/sorted reads | Slower writes, extra disk & RAM |

## Choosing a Shard Key
- High cardinality and even distribution (avoid monotonically increasing IDs or single hot tenants).
- Matches your most common query filter so queries hit **one shard** instead of fanning out to all shards.
- Rebalance safely using consistent hashing or directory-based routing.
