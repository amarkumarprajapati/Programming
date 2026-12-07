# 2. Control flow

| Task | Go |
| --- | --- |
| Check a condition | `if age >= 18 { ... }` |
| Repeat a fixed number of times | `for i := 0; i < 3; i++ { ... }` |
| Repeat while a condition holds | `for count > 0 { ... }` |
| Compare two values | `if a == b { ... }` |

Put the braces around the body. Go expects a boolean condition, so write `if name != ""` to check for a nonempty string. Use `break` to exit a loop and `continue` to skip to the next iteration.

**Try it.** Print the even numbers from 1 through 10 using a loop and `n % 2 == 0`.

## More examples

Go has `if`, `for`, and `switch`. `for` is the only loop.

The condition needs no parentheses. Braces are required.

A short statement before the condition declares a name that exists only inside the `if` / `else`.

A counted loop has an init, a condition, and a post statement. Each part is optional. A condition-only loop keeps going while the condition is true.

`switch` does not fall through. No `break` is needed. Cases can be expressions, not only constants.

```go
package main

import "fmt"

func main() {
	n := 7

	if n%2 == 0 {
		fmt.Println("even")
	} else {
		fmt.Println("odd")
	}

	if score := 80; score >= 60 {
		fmt.Println("pass", score)
	}

	sum := 0
	for i := 1; i <= 3; i++ {
		sum += i
	}
	fmt.Println("sum", sum)

	left := 2
	for left > 0 {
		fmt.Println("left", left)
		left--
	}

	day := "wed"
	switch day {
	case "mon", "tue", "wed", "thu", "fri":
		fmt.Println("weekday")
	case "sat", "sun":
		fmt.Println("weekend")
	default:
		fmt.Println("unknown")
	}
}
```

Output:

```text
odd
pass 80
sum 6
left 2
left 1
weekday
```
