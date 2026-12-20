# Redis — 03: Caching Patterns & Pitfalls

## Patterns

| Pattern | Flow | Best For |
| --- | --- | --- |
| **Cache-Aside (Lazy)** | Read cache → miss reads DB → write cache (`SET ... EX`) | General read-heavy apps (default choice) |
| **Write-Through** | App writes cache + DB together | Read-after-write freshness |
| **Write-Back (Behind)** | App writes cache → async flush to DB | Very high write throughput (accepts small loss risk) |

## 4 Classic Cache Failure Modes

1. **Cache Stampede (Thundering Herd):** hot key expires → huge spike hits DB.
   - **Fix:** mutex/singleflight lock, **TTL jitter** (`base + rand(0, 60)`), or background refresh.
2. **Cache Penetration:** repeated lookups for non-existent IDs always miss.
   - **Fix:** cache `null` sentinel with short TTL or check a **Bloom Filter**.
3. **Cache Avalanche:** many keys expire at once or Redis restarts.
   - **Fix:** random jitter on TTLs + Redis HA + circuit breaker.
4. **Hot Key:** one viral key saturates one shard.
   - **Fix:** short in-process local cache (L1) or key replication.

## Invalidation Rule
After updating PostgreSQL, **`DEL`** the key (rather than overwriting blindly) so concurrent stale writers don't win. Always compute critical checkout prices from the authoritative DB transaction.
