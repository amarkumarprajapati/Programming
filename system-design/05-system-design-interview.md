# 05 — System Design Interview Questions

> A structured reference for answering system design interviews using requirements → estimation → high-level architecture → deep dives → bottlenecks & trade-offs.

---

## Universal 4-Step Framework (45 min)

1. **Clarify requirements (5 min):** Functional goals, non-functional goals (latency, consistency vs availability, scale, durability).
2. **Back-of-the-envelope estimates (5 min):** DAU, QPS (peak = ~3× average), storage/day, read:write ratio.
3. **High-level design (15 min):** Clients → Load Balancer / API Gateway → Services → Cache → DB / Queue / Object Store.
4. **Deep dives & failure modes (20 min):** Partitioning/sharding, hot keys, idempotency, retries, replication lag, observability.

---

## Quick Estimation Numbers

| Metric | Rule of Thumb |
| --- | --- |
| 1 day | `86,400` seconds (~`10^5` seconds for quick math) |
| 1M requests/day | ~`12` req/sec average (~`36` peak) |
| L1/RAM/SSD/Network | RAM ~100 ns, SSD ~100 µs, intra-DC RPC ~0.5 ms, cross-region ~50–150 ms |
| Replication | Sync for strong consistency (higher latency); async for low latency / high availability |

---

## Core Design Problems Cheat Sheet

| System | Key Data Stores | Core Challenges & Solutions |
| --- | --- | --- |
| **URL Shortener** | SQL/NoSQL + Redis cache | Base62 encoding or Snowflake/counter range IDs, 301 vs 302 redirect, cache-aside for hot URLs, rate limiting |
| **Rate Limiter** | Redis (Lua / sorted sets) | Token bucket, sliding window log/counter, distributed sync via atomic Redis scripts, `429 Too Many Requests` |
| **Real-Time Location Tracking** | PostGIS / Redis GEO + Kafka + TSDB | WebSocket/MQTT ingestion, write batching, geohash/quadtree indexing, TTL for stale drivers, fallback on dropped writes |
| **Chat / Messaging** | WebSocket gateways + Cassandra/ScyllaDB + Redis | Connection registry, message ordering (sequence ID/Snowflake), fan-out for group chats, delivery/read receipts, offline queue |
| **Notification Service** | Queue (Kafka/SQS) + workers + DB | Priority queues, retries + DLQ, idempotency keys, user preferences, provider failover (FCM/APNs/SES/Twilio) |
| **News Feed** | Social graph DB + Redis timeline cache | Fan-out-on-write (normal users) vs fan-out-on-read (celebrities — hybrid), cursor pagination |
| **Distributed Job Scheduler** | DB + Queue + worker pool | Leader election / `SELECT ... FOR UPDATE SKIP LOCKED`, idempotent handlers, exponential backoff + dead-letter queue |

---

## Common Trade-Offs to Mention

- **SQL vs NoSQL:** ACID transactions & joins vs horizontal write scale & flexible schema.
- **Strong vs Eventual Consistency:** financial/inventory data vs feeds, analytics, likes.
- **Sync vs Async:** user-facing validation vs emails, webhooks, video processing, fan-out.
- **Push (WebSocket/SSE) vs Pull (polling):** real-time updates vs simplicity & caching.
- **Cache-Aside vs Write-Through:** read-heavy flexibility vs simpler staleness handling (always pair with TTL + invalidation).

---

## Practice Prompts

1. Design a **real-time location tracking** service for 100k concurrent drivers sending updates every 5 seconds.
2. Design a **distributed rate limiter** supporting per-user and per-API-key quotas across 20 API servers.
3. Design an **idempotent payment webhook processor** that handles retries and duplicate deliveries safely.
