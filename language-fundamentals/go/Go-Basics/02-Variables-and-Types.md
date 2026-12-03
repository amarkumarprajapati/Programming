# Variables and types

A variable has a name, a type, and a value. Inside `main`, use `:=` to declare a variable and let Go infer its type. Use `=` to assign a new value to an existing variable.

Replace the body of `main` from the previous lesson with these lines.

```go
title := "Read Go notes"
total := 5
var done int
var archived bool

fmt.Println(title, total, done, archived)
```

Run `go run .`. Expect `Read Go notes 5 0 false`. An `int` holds a whole number, a `string` holds text, and a `bool` holds `true` or `false`. When a declaration omits the initial value, Go uses the type's zero value. For example, integers start at zero and strings start empty.

**Practice.** Add `done = 2` above the print statement and predict the new output.

Next lesson → [Control flow and loops](03-Control-Flow-and-Loops.md)
