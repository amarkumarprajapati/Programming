# 03. Packages, interfaces, errors, and generics

A module defines the import path prefix and records dependencies in `go.mod`. Each package normally lives in a single directory. Export only the functions and types a caller needs. When your program grows, put its entry point in `cmd/tasktracker` and project-specific packages in `internal`.

An interface describes behavior. A type satisfies it by implementing the required methods. Define small interfaces near the caller that needs them. A handler that only loads tasks needs a getter interface even if its store also supports writes.

```go
type TaskFinder interface {
    Get(ctx context.Context, id int64) (Task, error)
}

var ErrTaskMissing = errors.New("task missing")

func missingTask(id int64) error {
    return fmt.Errorf("get task %d: %w", id, ErrTaskMissing)
}
```

This snippet uses `context`, `errors`, and `fmt`. Match a wrapped sentinel with `errors.Is(err, ErrTaskMissing)`. Use `errors.As` when the caller needs a specific error type. An interface is nil only when both its dynamic type and value are absent. Returning a typed nil pointer as an `error` produces a non-nil interface.

A type parameter lets the same operation work on multiple types while preserving compile-time checks.

```go
func Contains[T comparable](values []T, search T) bool {
    for _, value := range values {
        if value == search {
            return true
        }
    }
    return false
}
```

Use generics when the behavior is the same across types and an interface when behavior varies across implementations.

**Practice.** Implement `TaskFinder` with an in-memory map. Return a wrapped error for a missing ID. Confirm that a caller can still identify the missing task using `errors.Is`.
