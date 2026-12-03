# HTTP routes and JSON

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

**Practice.** Start the router with `http.ListenAndServe(":8080", routes())` in `main` and handle the returned error. Visit `http://localhost:8080/healthz` and check the JSON response.

Next lesson → [PostgreSQL and transactions](02-PostgreSQL-and-Transactions.md)
