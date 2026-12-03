# PostgreSQL and transactions

Start with a synchronized in-memory store. Then use a PostgreSQL driver with `database/sql`. Create one `*sql.DB` for the service and call `PingContext` during setup. A database handle manages a pool. Use parameterized queries and propagate the request context.

```go
err := db.QueryRowContext(ctx,
    "SELECT id, title, done FROM tasks WHERE id = $1", id,
).Scan(&task.ID, &task.Title, &task.Done)
```

Translate `sql.ErrNoRows` into your domain error. With `QueryContext`, close rows and check `rows.Err()` after iteration. For related writes, call `BeginTx`, defer rollback, use the transaction for every operation, and check the result of `Commit`.

**Practice.** Verify a valid create request returns 201 and that malformed JSON and a nonexistent task return their documented status codes. Run the same store contract checks for memory and PostgreSQL.

[Go database access guide](https://go.dev/doc/tutorial/database-access) · [PostgreSQL study guide](../../../05-databases/01-postgresql/README.md)

Next lesson → [Build the task tracker](../10-Task-Tracker-Project/01-Build-the-Task-Tracker.md)
