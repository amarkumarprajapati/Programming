# 5. Structs and methods

## Build a counter

Use a **struct** to hold data and **methods** to work with that data.

```go
package main

import "fmt"

type Counter struct {
	count int
}

func (c *Counter) increment() {
	c.count++
}

func main() {
	counter := Counter{}
	counter.increment()
	fmt.Println(counter.count) // 1
}
```

- `Counter{}` creates a counter. Its `count` field starts at zero.
- `(c *Counter)` is the **receiver**. Use `c.count` to access the counter's field. The `*` lets the method update the original counter.
- When initialization needs inputs or validation, use an ordinary function such as `NewCounter(start int)`. Call that function to create a counter with a chosen starting value.
- To share behavior across types, learn [interfaces](07-interfaces.md) after [pointers](06-pointers.md). For composition with embedded fields, see [advanced patterns](15-advanced.md).

**Try it.** Add a `reset()` method that sets the count back to zero.

## More examples

A struct holds fields. A method is a function with a receiver, the value written before the method name. There is no inheritance.

A value receiver sees a copy. Use it when the method does not change the struct.

A pointer receiver can change the original value. This is the usual choice when the struct is mutated, or when it is large.

You can take a pointer explicitly. Calling a pointer method on a variable also works: Go inserts the `&` for you.

```go
package main

import "fmt"

type User struct {
	Name  string
	Score int
}

func (u User) Label() string {
	return fmt.Sprintf("%s (%d)", u.Name, u.Score)
}

func (u *User) Add(n int) {
	u.Score += n
}

func main() {
	ada := User{Name: "Ada", Score: 1}
	ada.Add(4)
	fmt.Println(ada.Label())

	lin := &User{Name: "Lin"}
	lin.Add(2)
	fmt.Println(lin.Label())
}
```

Output:

```text
Ada (5)
Lin (2)
```
