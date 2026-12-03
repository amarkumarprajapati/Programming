# PostgreSQL learning guide

## Start here

1. [Setup, relational concepts, and SQL fundamentals](07-fundamentals.md)
2. [CRUD and joins command reference](01-operations.md)
3. [Aggregation, CTEs, windows, and set operations](02-aggregation.md)
4. [Data types, constraints, normalization, and schema design](05-schema-design.md)
5. [Advanced queries, JSONB, and stored code](08-advanced-sql.md)
6. [Transactions, MVCC, locking, and JavaScript](09-transactions-and-applications.md)
7. [Indexes and access methods](03-indexing.md)
8. [Execution plans, statistics, vacuum, and performance](04-performance.md)
9. [Roles, replication, partitioning, and backup commands](06-replication-partitioning.md)
10. [Administration and recovery concepts](10-administration.md)
11. [Practice exercises with solutions](11-practice.md)

The new chapters share the `postgres_study` schema in [setup.sql](setup.sql). The original command references contain independent examples with their own tables and sample names.

From this directory, use an existing local PostgreSQL server and an account allowed to create a practice database. Replace `postgres` with your database user if needed.

```powershell
createdb -h localhost -U postgres postgres_study_db
psql -h localhost -U postgres -d postgres_study_db -v ON_ERROR_STOP=1 -f setup.sql
psql -h localhost -U postgres -d postgres_study_db
```

In each new practice session run `SET search_path TO postgres_study, public;`. The setup script is intended for a fresh database. To check it loaded, run `SELECT count(*) FROM postgres_study.orders;` and expect **5**.

For version-specific syntax and the complete reference, see the [official PostgreSQL documentation](https://www.postgresql.org/docs/current/).
