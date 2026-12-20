# Caching — 01: Strategies & Pitfalls

## Strategies
| Pattern | How It Works | Pros | Cons |
| --- | --- | --- | --- |
| **Cache-Aside (Lazy)** | App checks cache → miss reads DB → fills cache | Caches only hot data; resilient | Cold read miss; possible staleness |
| **Write-Through** | App writes cache & DB synchronously | Cache always fresh | Higher write latency |
| **Write-Back (Behind)** | App writes cache; async flush to DB | Very fast writes | Risk of data loss on crash |
| **Read-Through** | Cache layer loads DB automatically on miss | Cleaner app code | Tighter coupling |

## Common Failure Modes
- **Stampede (Thundering Herd):** hot key expires → traffic spike hits DB. Fix: mutex/singleflight lock, jittered TTL, or background refresh.
- **Penetration:** missing IDs bypass cache every time. Fix: cache negative sentinel (`NULL` + short TTL) or Bloom filter.
- **Avalanche:** batch of keys expire simultaneously. Fix: random TTL jitter.
- **Hot Key:** one viral key overloads one shard. Fix: L1 local cache or key replication.
