# Messaging — 01: Queues vs Streams & Transactional Outbox

## Work Queue vs Event Stream

| Type | Examples | Semantics | Best For |
| --- | --- | --- | --- |
| **Task / Work Queue** | SQS, RabbitMQ, Celery/Redis | Message removed once acked by a worker | Background jobs, emails, webhooks, retries |
| **Event Log / Stream** | Kafka, Redpanda | Append-only log; multiple consumer groups replay by offset | Event sourcing, CDC, analytics, high-throughput pub/sub |

## Reliability Checklist
- Assume **at-least-once delivery** and make consumers **idempotent**.
- Retry transient failures with **exponential backoff + jitter**.
- Route poison messages to a **Dead-Letter Queue (DLQ)** after max retries.
- **Transactional Outbox Pattern:** save business state + outbox event in **one DB transaction**, then a relay worker publishes to Kafka/SQS so DB and queue never diverge.
