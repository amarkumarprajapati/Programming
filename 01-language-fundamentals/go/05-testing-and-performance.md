# 05. Testing, benchmarks, and fuzzing

Place tests in files ending in `_test.go`. A test function takes `*testing.T`. Use table-driven subtests to cover inputs that exercise the same behavior.

```go
package main

import "testing"

func TestRemaining(t *testing.T) {
    cases := []struct {
        name        string
        total, done int
        want        int
        wantError   bool
    }{
        {"some completed", 5, 2, 3, false},
        {"empty", 0, 0, 0, false},
        {"invalid", 2, 3, 0, true},
    }
    for _, tc := range cases {
        t.Run(tc.name, func(t *testing.T) {
            got, err := remaining(tc.total, tc.done)
            if got != tc.want || (err != nil) != tc.wantError {
                t.Fatalf("remaining(%d, %d) = %d, %v; want %d, error=%t",
                    tc.total, tc.done, got, err, tc.want, tc.wantError)
            }
        })
    }
}
```

- Run `go test ./...` and `go vet ./...`. On a platform with race detector support, run `go test -race ./...` under workloads that exercise shared state.
- Use `httptest.NewRecorder` and `httptest.NewRequest` to check handler status codes, headers, and JSON bodies.
- Add a benchmark for filtering a fixed task list. Run `go test -run '^$' -bench . -benchmem` in its package and compare time and allocations before and after a change.
- Add `FuzzParseTask` for a task parser and run `go test -fuzz '^FuzzParseTask$' -fuzztime 10s` in that package. Seed it with valid JSON, empty input, and malformed JSON. Check that accepted titles satisfy your validation rules.
- Use a CPU or heap profile from a reproducible benchmark to locate expensive work before optimizing.

**Practice.** Add tests for the missing-task error, cancellation using a context, and a concurrent read/write path in your store.
