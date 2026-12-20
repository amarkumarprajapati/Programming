# Redis — 05: Distributed Locks, Rate Limiting & Pub/Sub

## Distributed Lock (Safe Acquire & Release)
Acquire atomically with a unique owner token:
```text
SET lock:order:99 <uuid-token> NX PX 5000
```
Release with a **Lua script** so you never delete another worker's lock after expiry:
```lua
if redis.call("GET", KEYS[1]) == ARGV[1] then
  return redis.call("DEL", KEYS[1])
else
  return 0
end
```

## Rate Limiting
- **Fixed Window:** `INCR rate:{user}:{min}` + `EXPIRE 60` (simple, bursty at boundary).
- **Sliding Window Log (`ZSET`):** store request timestamps, `ZREMRANGEBYSCORE` old ones, check `ZCARD` (accurate).
- **Token Bucket (Lua):** smooth average rate + controlled bursts.

## Pub/Sub vs Streams

| Feature | Pub/Sub | Streams |
| --- | --- | --- |
| Persistence | None (fire-and-forget) | Stored on disk/RAM |
| Offline consumers | Miss messages | Replay from last offset |
| Consumer groups | No | Yes (`XREADGROUP` + `XACK`) |
| Best for | Live UI events, cache invalidation fan-out | Reliable job pipelines, event sourcing |
