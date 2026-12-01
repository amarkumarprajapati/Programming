# 02. Middleware, PostgreSQL, and HTTP tests

## Add middleware

`gin.Default()` installs request logging and panic recovery. Register additional middleware with `router.Use` for the entire API or `tasks.Use` for the task routes. Add group middleware before registering the group's routes. A timing middleware records the start time, calls `c.Next()`, and reads `c.Writer.Status()` after the handler returns. When rejecting a request in middleware, use `AbortWithStatusJSON` and return.

[Gin middleware documentation](https://gin-gonic.com/en/docs/middleware/using-middleware/)

## Persist tasks

1. Define a store with `Create(ctx context.Context, title string) (Task, error)` and `Get(ctx context.Context, id int64) (Task, error)`. Pass the store to `newRouter` and pass `c.Request.Context()` to each store call.
2. Implement the store with `database/sql` and a PostgreSQL driver. Use `INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, done` with `QueryRowContext`. Translate `sql.ErrNoRows` from the read query into a missing-task error.
3. Return 201 with the stored task and a `Location` header after a successful insert. Return 200 for a retrieved task, 404 for a missing task, and 500 for unexpected store failures. Log internal errors outside the response body.
4. Add the list and completion routes from the [Go capstone](../../01-language-fundamentals/go/10-Task-Tracker-Project/01-Build-the-Task-Tracker.md). Serve the Gin router as the handler of an `http.Server` to apply the [timeout and shutdown guidance](../../01-language-fundamentals/go/10-Task-Tracker-Project/02-Run-and-Deploy-the-Service.md).

[PostgreSQL study guide](../../05-databases/01-postgresql/README.md)

## Test the router

Save this as `main_test.go` beside the chapter 1 example. Run `go test ./...`. After adding the store, pass an in-memory store to `newRouter` and extend the tests to cover create, read, and missing tasks.

```go
package main

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
)

func TestInvalidTaskTitle(t *testing.T) {
    req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks",
        strings.NewReader(`{"title":"   "}`))
    req.Header.Set("Content-Type", "application/json")
    res := httptest.NewRecorder()

    newRouter().ServeHTTP(res, req)

    if res.Code != http.StatusBadRequest {
        t.Fatalf("status = %d, want 400; body = %s", res.Code, res.Body)
    }
}
```
