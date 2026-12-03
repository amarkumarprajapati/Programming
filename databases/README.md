# Databases and caching

1. Start with [PostgreSQL](01-postgresql/README.md). Learn SQL, indexes, schema design, and transactions. Use PostgreSQL as the durable store for the [Go task tracker](../01-language-fundamentals/go/10-Task-Tracker-Project/01-Build-the-Task-Tracker.md).
2. Work through [MongoDB](02-mongodb/README.md) for document queries, aggregation, and schema validation. Compare how a nested document and a relational schema represent the same data.
3. Learn [Redis cache-aside](03-redis/01-redis-cache-guide.md). Trace a cache miss, an update, and expiration before introducing caching to a service.

**Project.** Add an index to a query against a practice database. Compare execution plans before and after the change and describe the tradeoff for writes.
