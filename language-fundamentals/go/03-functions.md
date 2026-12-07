# 3. Functions

## Write and call a function

Start with `func`, then write the function name, its typed parameters, and its return type.

```go
package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

func main() {
	answer := add(2, 3)
	fmt.Println(answer) // 5
}
```

Read `func add(a int, b int) int` as "add takes two integers and returns an integer." Place it outside `main`, and call it inside `main`. For a function that only prints, omit the return type, as in `func greet(name string)`.

**Try it.** Write `multiply(a, b int) int` and call it with `4` and `5`.

Once that feels comfortable, try an anonymous function. Inside `main`, write `double := func(n int) int { return n * 2 }` and call `double(3)`. The [errors lesson](08-errors.md) explains why functions sometimes return two values.

## More examples

Form:

```text
func name(parameters) results {
    body
}
```

The rest of the grammar is in [SYNTAX.md](SYNTAX.md).

- No parameters and no result: `func ping()`.
- The type sits after the name: `name string`, not `string name`.
- When parameters share a type, write it once: `func add(a, b int) int`.
- Two results are common. The second is almost always `error`. Call it as `q, err := divide(10, 2)`.
- Named results exist inside the function and start at zero. A bare `return` sends them.
- A variadic parameter (`nums ...int`) is a `[]int` inside the function. Pass a slice with `total(nums...)`.
- `func(int) int` means "takes an int, returns an int". Name that signature with `type Mapper func(int) int` when you use it often.
- `_` drops a return value you do not need.
- A function literal can use variables from the surrounding function.
- `defer` runs when the function returns, last deferred call first. Use it to close a file or release a lock.

```go
package main

import "fmt"

func ping() {
	fmt.Println("pong")
}

func greet(name string) {
	fmt.Println("hi", name)
}

func add(a, b int) int {
	return a + b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

func origin() (x, y int) {
	x = 1
	y = 2
	return
}

func total(nums ...int) int {
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return sum
}

func apply(n int, fn func(int) int) int {
	return fn(n)
}

type Mapper func(int) int

func applyMapper(n int, fn Mapper) int {
	return fn(n)
}

func double(n int) int {
	return n * 2
}

func main() {
	ping()
	greet("Ada")

	fmt.Println("add", add(2, 40))

	q, err := divide(10, 2)
	if err != nil {
		fmt.Println("error", err)
		return
	}
	fmt.Println("10/2 =", q)

	_, err = divide(1, 0)
	fmt.Println("bad divide:", err)

	x, y := origin()
	fmt.Println("origin", x, y)

	fmt.Println("total", total(1, 2, 3, 4))

	nums := []int{5, 5}
	fmt.Println("spread", total(nums...))

	times3 := func(n int) int {
		return n * 3
	}
	fmt.Println("apply", apply(7, times3))
	fmt.Println("named func value", applyMapper(21, double))

	step := 10
	addStep := func(n int) int {
		return n + step
	}
	fmt.Println("closure", addStep(5))

	defer fmt.Println("3. deferred, runs last")
	defer fmt.Println("2. deferred, runs second")
	fmt.Println("1. normal line")
}
```

Output:

```text
pong
hi Ada
add 42
10/2 = 5
bad divide: cannot divide by zero
origin 1 2
total 10
spread 10
apply 21
named func value 42
closure 15
1. normal line
2. deferred, runs second
3. deferred, runs last
```
