# PostgreSQL administration and recovery

## Roles, authentication, and permissions

A role can own objects, hold privileges, and inherit privileges through membership. A role with `LOGIN` can authenticate. The first matching `pg_hba.conf` entry selects the authentication rule for a connection. Object privileges are checked after authentication. A reader typically needs `CONNECT` on the database, `USAGE` on the schema, and `SELECT` on the tables. Grant privileges to group roles and assign those roles to login identities.

```sql
CREATE ROLE postgres_study_reader NOLOGIN;
GRANT CONNECT ON DATABASE postgres_study_db TO postgres_study_reader;
GRANT USAGE ON SCHEMA postgres_study TO postgres_study_reader;
GRANT SELECT ON ALL TABLES IN SCHEMA postgres_study TO postgres_study_reader;
ALTER DEFAULT PRIVILEGES IN SCHEMA postgres_study
    GRANT SELECT ON TABLES TO postgres_study_reader;
```

Run the default-privileges command as the role that creates future tables, or specify that role with `FOR ROLE`. Row-level security (RLS) adds policy checks per row. `USING` controls visible or targetable rows, and `WITH CHECK` controls proposed row values. Test policies using the actual application role because owners generally bypass RLS unless forced, and superusers and roles with `BYPASSRLS` bypass it.

## Query plans and maintenance

```sql
EXPLAIN (ANALYZE, BUFFERS)
SELECT * FROM orders
WHERE customer_id = 1
ORDER BY placed_at DESC, id DESC;
```

`EXPLAIN` shows estimates. `ANALYZE` executes the statement and reports actual rows, loops, and timings. Compare estimated versus actual row counts to spot inaccurate selectivity estimates. A sequential scan is often best for tiny tables. For large tables, a B-tree on `(customer_id, placed_at DESC, id DESC)` can find one customer's rows and satisfy that sort. GIN supports common JSONB, array, and text search lookups. GiST supports range and spatial operations with suitable operator classes. BRIN summarizes page ranges and works well when values correlate with physical row order.

Autovacuum performs routine vacuum and analyze work. Vacuum makes space reusable and freezes old transaction IDs. Analyze refreshes planner statistics. `VACUUM FULL` rewrites the table and takes an exclusive lock. Check `pg_stat_activity` for session state, `pg_locks` or `pg_blocking_pids(pid)` for blocking, and `pg_stat_statements` for aggregate statement statistics when that extension is configured. Use connection pooling to limit concurrent server connections.

## WAL, checkpoints, and replication

Write-ahead logging (WAL) records changes before modified data pages are persisted. Crash recovery replays WAL from the relevant checkpoint. Physical replication ships WAL to a standby for the cluster. Logical replication publishes changes for selected tables and generally requires separate schema changes on subscribers. Asynchronous replicas can lag, so route reads that must immediately see a write to the primary or explicitly wait for replay. Replication slots can retain WAL while consumers lag. Monitor retained WAL and disk usage.

Partitioning uses a single logical table with physical partitions. Range partitioning works for time windows, list partitioning for explicit categories, and hash partitioning for distributing keys. Matching predicates can allow partition pruning. A primary key or unique constraint on a partitioned table must include every partition-key column. Use partitioning when pruning or partition-level maintenance helps the workload.

## Backups and restores

```powershell
pg_dump -h localhost -U postgres -Fc -f postgres_study.dump postgres_study_db
createdb -h localhost -U postgres postgres_study_restore
pg_restore -h localhost -U postgres --exit-on-error -d postgres_study_restore postgres_study.dump
psql -h localhost -U postgres -d postgres_study_restore -c "SELECT count(*) FROM postgres_study.orders;"
```

Expect 5 orders in a fresh copy of the practice database. A logical dump captures objects in one database. Use `pg_dumpall --globals-only` for cluster-level objects such as roles and tablespaces. A physical base backup plus archived WAL supports point-in-time recovery. Practice restoring to an isolated server or database and check data counts, permissions, and critical queries. Recovery point objective measures tolerable data loss. Recovery time objective measures tolerable downtime.

See the [official server administration manual](https://www.postgresql.org/docs/current/admin.html).
