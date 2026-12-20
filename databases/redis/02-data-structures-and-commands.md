# Redis — 02: Data Structures & Commands

| Type | Key Commands | Common Use Case |
| --- | --- | --- |
| **String** | `SET k v EX 60`, `GET k`, `INCR`, `MGET` | Cache JSON, counters, sessions |
| **Hash** | `HSET`, `HGET`, `HGETALL`, `HINCRBY` | User/product objects (update single fields!) |
| **List** | `LPUSH`, `RPUSH`, `LPOP`, `RPOP`, `LRANGE` | Simple queues, recent activity feed |
| **Set** | `SADD`, `SREM`, `SISMEMBER`, `SINTER` | Unique tags, online users, mutual friends |
| **Sorted Set (`ZSET`)** | `ZADD`, `ZRANGE`, `ZREVRANGE`, `ZSCORE` | Leaderboards, delayed jobs, sliding-window rate limiter |
| **Stream** | `XADD`, `XREADGROUP`, `XACK` | Persistent event logs with consumer groups |
| **HyperLogLog** | `PFADD`, `PFCOUNT` | Approximate unique counts (tiny ~12 KB RAM!) |
| **Bitmap** | `SETBIT`, `GETBIT`, `BITCOUNT` | Daily active user flags, feature toggles |

## Key & TTL Essentials
```text
EXPIRE product:KB 60      # expire in 60s
TTL product:KB            # seconds left (-1 = no expiry, -2 = missing)
SET lock:1 tok NX PX 5000 # set ONLY if not exists, expire in 5000ms
```

> Never run `KEYS *` in production (blocks single-threaded Redis!). Use `SCAN` instead.
