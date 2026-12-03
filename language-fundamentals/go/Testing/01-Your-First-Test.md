# Your first test

In the module from [returning and handling errors](../02-Functions-and-Errors/02-Returning-and-Handling-Errors.md), create `main_test.go` next to `main.go`. Keep the version of `remaining` that returns a count and an error. Place tests in files ending in `_test.go`. A test function takes `*testing.T`. Use table-driven subtests to cover inputs that exercise the same behavior.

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

Run `go test -v ./...` from the module folder. Look for `PASS` next to each case. Add a case for five completed tasks out of five and expect zero remaining with no error.

Next lesson → [Benchmarks, fuzzing, and races](02-Benchmarks-Fuzzing-and-Races.md)
