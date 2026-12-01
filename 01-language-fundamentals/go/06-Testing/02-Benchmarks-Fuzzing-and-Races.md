# Benchmarks, fuzzing, and races

Return to this lesson after you have a parser, HTTP handler, or concurrent store to exercise.

- Run `go test ./...` and `go vet ./...`. On a platform with race detector support, run `go test -race ./...` under workloads that exercise shared state.
- Use `httptest.NewRecorder` and `httptest.NewRequest` to check handler status codes, headers, and JSON bodies.
- Add a benchmark for filtering a fixed task list. Run `go test -run '^$' -bench . -benchmem` in its package and compare time and allocations before and after a change.
- Add `FuzzParseTask` for a task parser and run `go test -fuzz '^FuzzParseTask$' -fuzztime 10s` in that package. Seed it with valid JSON, empty input, and malformed JSON. Check that accepted titles satisfy your validation rules.
- Use a CPU or heap profile from a reproducible benchmark to locate expensive work before optimizing.

**Practice.** Add tests for the missing-task error, cancellation using a context, and a concurrent read/write path in your store.

Next lesson → [Readers, writers, and streaming](../07-Files-and-Tooling/01-Readers-Writers-and-Streaming.md)
