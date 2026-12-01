# Control flow and loops

Replace your existing `main` function with this one and keep `package main` and `import "fmt"` above it.

```go
func main() {
	total := 5
	var done int

	for done < 2 {
		done++
	}

	if done == total {
		fmt.Println("All tasks done")
	} else {
		fmt.Println(total-done, "tasks remaining")
	}
}
```

Run `go run .`. It prints `3 tasks remaining`.

- `total := 5` declares a local variable. Go infers its type as `int`, a whole number. Use `total = 6` to update it.
- `var done int` declares an integer that starts at zero. Strings start empty and booleans start at `false`.
- `for done < 2` repeats while the comparison is true. `done++` adds one each time. Trace the values of `done` on paper.
- `if done == total` compares two values. Go executes the first block when they are equal and the `else` block otherwise.

**Practice.** Change `total` to 2 and predict which message the program prints.

Next lesson → [Parameters and return values](../02-Functions-and-Errors/01-Parameters-and-Return-Values.md)
