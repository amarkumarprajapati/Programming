# Returning and handling errors

What should happen if 7 tasks are complete when only 5 exist? Replace the entire contents of `main.go` with this version. It returns both the count and an error. A `nil` error means the calculation succeeded.

```go
package main

import "fmt"

func remaining(total, done int) (int, error) {
    if total < 0 || done < 0 || done > total {
        return 0, fmt.Errorf("invalid totals: total=%d done=%d", total, done)
    }
    return total - done, nil
}

func main() {
    count, err := remaining(5, 2)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Printf("%d tasks remaining\n", count)
}
```

Run `go fmt ./...`, then `go run .`. Expect `3 tasks remaining`. Run `go build ./...` to check that all packages build.

**Practice.** Add a completion percentage function. Reject invalid totals and decide how to represent an empty task list. Check the cases `0/0`, `2/5`, and `5/5`.

Next lesson → [Arrays, slices, and maps](../03-Collections/01-Arrays-Slices-and-Maps.md)
