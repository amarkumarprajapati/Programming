# 1. Basics

Save the complete Go example below as `main.go` and run `go run main.go`. Go starts at `main()`. Put the statements from the small examples inside that function.

| Go | What it stores |
| --- | --- |
| `name := "Ada"` | `string` |
| `age := 21` | `int`, a whole number |
| `price := 9.5` | `float64`, a number with a fractional part |
| `ready := true` | `bool` |
| `const max = 10` | A constant |

Use `:=` to declare a local variable and `=` to change it later. Use `var` when you want to write the type explicitly or start with its zero value.

```go
count := 1
count = 2
var total int // starts at 0
fmt.Println(count, total) // 2 0
```

Go keeps a variable's type. For example, convert an `int` before adding it to a `float64` with `float64(count) + 0.5`. Integer division such as `5 / 2` gives `2`. Use `5.0 / 2` for `2.5`.

**Try it.** Print your name, age, and a boolean using three variables.

## More examples

Every program starts at `func main` in `package main`.

`var name type = value` writes the type into the program. `:=` declares a variable and infers the type. Use `:=` inside functions.

A declared variable you do not set gets its zero value. Numbers are `0`, strings are `""`, bools are `false`, and pointers and slices are `nil`.

`const` is for values known at compile time. You cannot assign to it later.

Common types: `string`, `bool`, `int`, `int64`, `float64`, `byte` (`uint8`), `rune` (`int32`, one Unicode code point). `'A'` is a rune, not a one-character string.

```go
package main

import "fmt"

func main() {
	var language string = "Go"

	version := 1.27
	ready := true

	fmt.Println(language, version, ready)

	var count int
	var label string
	fmt.Printf("zero int=%d zero string=%q\n", count, label)

	const pi = 3.14159
	fmt.Println("pi", pi)

	letter := 'A'
	fmt.Printf("rune %c code %d\n", letter, letter)
}
```

Output:

```text
Go 1.27 true
zero int=0 zero string=""
pi 3.14159
rune A code 65
```
