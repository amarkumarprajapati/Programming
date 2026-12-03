# Formatting and checking code

Run these commands from the practice module.

```text
go fmt ./...
go vet ./...
go test ./...
```

`go fmt` formats source files. `go vet` reports suspicious code, such as a print format that expects a different argument type. `go test` runs the tests. When you add dependencies, run `go mod tidy`, review its changes, and commit `go.mod` and `go.sum` if present.

Next lesson → [Goroutines and channels](../08-Concurrency/01-Goroutines-and-Channels.md)
