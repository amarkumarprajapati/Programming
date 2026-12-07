# Learn Go

Start with the first five lessons. Each one opens with basic Go syntax or a small example you can run. Copy one complete example into `main.go`, run `go run main.go`, then try the exercise.

1. [Your first program and data types](01-basics.md)
2. [Conditions and loops](02-control-flow.md)
3. [Write and call a function](03-functions.md)
4. [Arrays, slices, and maps](04-collections.md)
5. [Structs and methods](05-structs.md)

Build a [shopping list](PRACTICE.md) to practice functions, slices, and structs. Keep [Go syntax](SYNTAX.md) handy as a reference.

## Continue after the basics

### Core language

5. **Structs and methods** — [05-structs.md](05-structs.md)  
   Group data and behavior. A method's receiver is the value it belongs to.

6. **Pointers** — [06-pointers.md](06-pointers.md)  
   Share and update a value. A pointer holds the address of that value.

7. **Interfaces** — [07-interfaces.md](07-interfaces.md)  
   Small method sets. No `implements` keyword.

8. **Errors** — [08-errors.md](08-errors.md)  
   Errors are values. Wrap them so callers keep the cause.

9. **Packages** — [09-packages.md](09-packages.md)  
   Split code across folders. Exported names start with a capital letter.

### Everyday backend

10. **JSON** — [10-json.md](10-json.md)  
    Encode and decode structs.

11. **HTTP** — [11-http.md](11-http.md)  
    A JSON API in the standard library.

12. **Concurrency** — [12-concurrency.md](12-concurrency.md)  
    Goroutines, channels, `WaitGroup`.

### Advanced

13. **Generics** — [13-generics.md](13-generics.md)  
    One function for many types, checked by the compiler.

14. **Testing** — [14-testing.md](14-testing.md)  
    `go test` and table-driven tests.

15. **Advanced patterns** — [15-advanced.md](15-advanced.md)  
    `context` cancellation, `select`, struct embedding, a worker pool.

## What to learn after this folder

- **Project layout.** Commands in `cmd/`, libraries in internal packages. Start with one module, one `go.mod`.
- **The standard library.** `net/http`, `encoding/json`, `context`, `database/sql`, `log/slog`, `time`, `os`.
- **Modules.** `go get`, semantic versions, `go mod tidy`.
- **A database.** `database/sql` plus a driver such as `pgx` for Postgres.
- **A router** only when you need one. `chi` and `echo` are common choices. The standard library is enough at first.
- **Context through every request.** Pass `r.Context()` into database and outbound HTTP calls so a cancelled request stops the work.
- **Profiling.** `net/http/pprof` and `go test -bench`.
- **Official tour.** https://go.dev/tour and https://go.dev/doc/effective_go

## Suggested pace

Read one lesson, then change a value in the sample and predict the new output. Go rejects unused local variables and imports. Check returned errors before using the result.
