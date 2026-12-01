# 01. Setup, syntax, and functions

Install a supported Go release from [Go downloads](https://go.dev/dl/). The routing examples in chapter 6 use Go 1.22 or later. Use PowerShell to create a practice module.

```powershell
New-Item -ItemType Directory go-task-tracker
Set-Location go-task-tracker
go version
go mod init example.com/tasktracker
```

Create `main.go`. A program starts in `main` in package `main`. Imports are per file. Go requires imported packages and local variables to be used.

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

- Use `var count int` for a declaration with the zero value. Use `count := 3` to infer a local variable's type.
- Use explicit conversions such as `float64(done) / float64(total)` for a fractional result. Integer division truncates toward zero.
- Use `for` for counted loops, conditional loops, and iteration with `range`. Use `switch` for discrete choices. Cases end automatically unless you use `fallthrough`.
- Use `defer` to schedule cleanup when a function returns. Deferred calls execute in reverse order.

**Practice.** Add a completion percentage function. Reject invalid totals and decide how to represent an empty task list. Check the cases `0/0`, `2/5`, and `5/5`.
