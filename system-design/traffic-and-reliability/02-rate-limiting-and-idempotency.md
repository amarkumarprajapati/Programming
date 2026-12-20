# Traffic — 02: Rate Limiting & Idempotency

## Rate Limiting Algorithms

| Algorithm | Behavior | Trade-Off |
| --- | --- | --- |
| **Token Bucket** | Refills tokens steadily; allows controlled bursts | Best general-purpose choice |
| **Leaky Bucket** | Drains queue at a constant rate | Smooths bursts; may add latency |
| **Fixed Window** | Counter resets every N seconds | Allows 2× burst at window boundary |
| **Sliding Window** | Smooths across rolling window | Most accurate; slightly more memory/compute |

Return `429 Too Many Requests` with `Retry-After` header. In distributed setups, store counters/buckets in **Redis** using atomic Lua scripts.

## Idempotency
An operation is **idempotent** if executing it multiple times produces the same final state (critical for payments, order creation, and retried webhooks).
- Client sends an `Idempotency-Key` header (UUID).
- Server stores key + result atomically in DB/Redis; duplicate keys return the saved response instead of charging twice.
