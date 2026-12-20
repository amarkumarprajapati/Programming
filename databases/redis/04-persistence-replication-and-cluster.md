# Redis — 04: Persistence, Eviction & Scaling

## Persistence: RDB vs AOF

| Mode | How It Works | Pros | Cons |
| --- | --- | --- | --- |
| **RDB (Snapshot)** | Periodic point-in-time dump | Fast restarts, compact files | Can lose minutes of recent writes |
| **AOF (Append-Only File)** | Logs every write command | Higher durability (`everysec`) | Larger files, slightly slower replay |

Production often enables **both** (RDB + AOF).

## Memory Eviction Policies (`maxmemory-policy`)
- **`noeviction`:** return error on writes when full (default — safe for queues/locks).
- **`allkeys-lru`:** evict least recently used keys (most common for pure caches).
- **`allkeys-lfu`:** evict least frequently used keys (great for skewed traffic).
- **`volatile-lru` / `volatile-ttl`:** evict only keys that have a TTL set.

## Scaling & High Availability
- **Replication:** primary handles writes; replicas scale reads (async replication).
- **Sentinel:** monitors primary and performs automatic failover (HA without sharding).
- **Redis Cluster:** shards data across **16,384 hash slots** across multiple primaries with built-in replication & failover. Use hash tags `{user:42}:profile` to colocate related keys on the same slot.
