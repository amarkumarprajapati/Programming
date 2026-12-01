# 06. HTTP, JSON, and PostgreSQL

Start with a standard library router. Add the following function to a package that imports `net/http`, and use its result as the server's handler.

```go
func routes() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        _, _ = w.Write([]byte("{\"status\":\"ok\"}\n"))
    })
    return mux
}
```

Add `GET /tasks/{id}` and parse `r.PathValue("id")` with `strconv.ParseInt`. Reject invalid IDs with 400, respond with 404 for missing tasks, and log unexpected store errors before returning a generic 500. Use `json.Encoder` for responses. For POST requests, limit the body with `http.MaxBytesReader`, reject unknown fields with `DisallowUnknownFields`, and decode a second time to require EOF after the first JSON document. Validate the title before storing it.

Start with a synchronized in-memory store. Then use a PostgreSQL driver with `database/sql`. Create one `*sql.DB` for the service and call `PingContext` during setup. A database handle manages a pool. Use parameterized queries and propagate the request context.

```go
err := db.QueryRowContext(ctx,
    "SELECT id, title, done FROM tasks WHERE id = $1", id,
).Scan(&task.ID, &task.Title, &task.Done)
```

Translate `sql.ErrNoRows` into your domain error. With `QueryContext`, close rows and check `rows.Err()` after iteration. For related writes, call `BeginTx`, defer rollback, use the transaction for every operation, and check the result of `Commit`.

**Practice.** Verify a valid create request returns 201 and that malformed JSON and a nonexistent task return their documented status codes. Run the same store contract checks for memory and PostgreSQL.

[Go database access guide](https://go.dev/doc/tutorial/database-access) · [PostgreSQL study guide](../../05-databases/01-postgresql/README.md)
