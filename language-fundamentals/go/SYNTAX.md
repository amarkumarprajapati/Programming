# Go syntax

A writing reference for the lessons in this folder.

Function forms are in [03-functions.md](03-functions.md).

## A file

```go
// Package clause. Every file in one folder shares one package name.
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.ToUpper("go"))
}
```

| Rule | What to write |
| --- | --- |
| Start of program | `package main` and `func main()` |
| Library file | `package mathutil` and no `main` |
| Comments | `// line` or `/* block */` |
| Semicolons | Leave them out. The compiler inserts them. |
| Braces | Required. `{` stays on the same line as `if`, `for`, and `func`. |
| One statement per line | A newline ends the statement. |

```go
if ready {          // legal
}

if ready
{                   // compile error: unexpected newline before {
}
```

## Names

```go
var count int       // visible only in this package
var Count int       // exported: other packages can use it

func add(a, b int) int { return a + b }   // private
func Add(a, b int) int { return a + b }   // public
```

A capital letter means exported. Other packages can use that name.

`MixedCaps` is the usual style. `mixed_caps` is not.

## Variables

```go
count := 0            // declare and assign. Only inside a function.
const name = "Ada"    // compile-time constant. Cannot assign later.
count = 1             // assign to a name that already exists

var score int         // package or function scope. Starts at 0.
var label string = "ok"
```

`:=` is for a new variable. `=` is for one that already exists. At least one name on the left of `:=` must be new:

```go
name, err := find()   // both new
name, err = find()    // both already declared
name, err := find()   // legal again only if one of them is new
```

Throw a value away with `_`:

```go
name, _ := find()     // ignore the error (fine in examples, rare in real code)
_, err := find()
```

Swap without a temp variable:

```go
a, b = b, a
```

## Types you will type constantly

```go
var (
	name   string  // ""
	count  int     // 0
	price  float64 // 0
	ready  bool    // false
	notes  []string // nil slice
	scores map[string]int // nil map
	user   *User   // nil pointer
)
```

Convert with `Type(value)`, not `(Type)value`:

```go
n := int(3.9)          // 3, truncates
s := string(65)        // "A" only because 65 is a rune. Do not use this to turn numbers into digits.
text := fmt.Sprint(65) // "65"
```

`byte` is `uint8`. `rune` is `int32` and means one Unicode code point. `"A"` is a string. `'A'` is a rune.

## Strings

```go
s := "line\nnext"
raw := `C:\path  and  "quotes"  stay literal`

fmt.Println(len(s))                 // bytes, not characters
fmt.Println(s + " " + raw)
fmt.Printf("hi %s %d\n", "Ada", 3)
```

Build a string with `fmt.Sprintf`:

```go
msg := fmt.Sprintf("hello %s", name)
```

## Operators

```go
a + b    a - b    a * b    a / b    a % b
a == b   a != b   a < b    a > b    a <= b    a >= b
a && b   a || b   !ready
x & y    x | y    x << 1   x >> 1   // bits
```

`++` and `--` are statements, not expressions. This does not compile:

```go
n := i++        // illegal
result = a > b ? a : b   // illegal, there is no ternary
```

Write:

```go
i++
bigger := a
if b > a {
	bigger = b
}
```

`&&` and `||` stop as soon as the result is known.

## If, for, switch

```go
if n < 0 {
	fmt.Println("negative")
} else if n == 0 {
	fmt.Println("zero")
} else {
	fmt.Println("positive")
}

// declare, then test. limit exists only inside the if/else.
if limit := 10; n > limit {
	fmt.Println("over", limit)
}

for i := 0; i < 3; i++ {
	fmt.Println(i)
}

for n > 0 { // condition only
	n--
}

for { // infinite. Leave with return or break.
	break
}

for i, name := range names {
	fmt.Println(i, name)
}

switch day {
case "sat", "sun":
	fmt.Println("weekend")
default:
	fmt.Println("weekday")
}
```

`switch` does not fall through. Use `fallthrough` only when you really want the next case.

`break` exits `for` or `switch`. `continue` skips to the next loop turn.

## Functions

Shape:

```text
func name(parameters) returnTypes { body }
```

```go
func ping() {
	fmt.Println("pong")
}

func greet(name string) {
	fmt.Println("hi", name)
}

func add(a int, b int) int {
	return a + b
}

func add(a, b int) int { // one type for both when they match
	return a + b
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divide by zero")
	}
	return a / b, nil
}

func origin() (x, y int) { // named results. They start at 0.
	x = 1
	y = 2
	return // bare return sends x and y
}

func total(nums ...int) int { // variadic: zero or more ints
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return sum
}
```

Call them:

```go
ping()
greet("Ada")
sum := add(2, 3)

q, err := divide(10, 2)
if err != nil {
	return err
}

x, y := origin()
all := total(1, 2, 3)

slice := []int{4, 5}
total(slice...) // pass each element of the slice
```

A function value:

```go
double := func(n int) int {
	return n * 2
}
fmt.Println(double(21))

apply(10, double)

func apply(n int, fn func(int) int) int {
	return fn(n)
}
```

Name a function type when you pass it around often:

```go
type Mapper func(int) int

func apply(n int, fn Mapper) int {
	return fn(n)
}
```

`defer` runs the call when the function returns. Last deferred call runs first.

```go
func read() error {
	f, err := os.Open("notes.txt")
	if err != nil {
		return err
	}
	defer f.Close()
	// use f
	return nil
}
```

Methods are functions with a receiver. The receiver is the value the method belongs to, written before the name:

```go
type User struct {
	Name string
}

func (u User) Label() string { // copy of u
	return u.Name
}

func (u *User) Rename(name string) { // updates the caller's User
	u.Name = name
}
```

Call: `user.Label()` and `user.Rename("Lin")`.

## Collections

```go
nums := [3]int{1, 2, 3}          // array, length fixed
evens := []int{2, 4, 6}          // slice
evens = append(evens, 8)
first := evens[0]
some := evens[1:3]               // index 1 up to, not including, 3

scores := map[string]int{
	"ada": 10,
}
scores["lin"] = 8
value, ok := scores["ada"]       // ok is false when the key is missing
delete(scores, "lin")
```

`len(evens)` is the length. `cap(evens)` is how many elements fit before a new backing array.

Indexing out of range panics.

## Structs

```go
type User struct {
	ID   int
	Name string
}

ada := User{ID: 1, Name: "Ada"}
lin := User{Name: "Lin"}         // ID is 0
fmt.Println(ada.Name)

team := []User{
	{ID: 1, Name: "Ada"},
	{ID: 2, Name: "Lin"},
}
```

## Pointers

```go
n := 10
p := &n     // p's type is *int, the address of n
fmt.Println(*p) // 10
*p = 11         // n is now 11

var missing *User
if missing == nil {
	fmt.Println("no user")
}
```

Pass `&user` when the function's parameter is `*User`.

## Interfaces

```go
type Notifier interface {
	Notify(message string) string
}

func send(n Notifier) {
	fmt.Println(n.Notify("hi"))
}
```

Any type with a matching `Notify` method can be passed. No `implements` line.

An empty interface accepts any value. Write `any`:

```go
func show(v any) {
	fmt.Println(v)
}
```

## Errors

```go
func load(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("bad id %d", id)
	}
	return "Ada", nil
}

name, err := load(1)
if err != nil {
	return err
}
```

`nil` error means success. Check `err` before using the other result.

## Imports and packages

```go
import "fmt"

import (
	"fmt"
	"strings"

	"golanglearn/09-packages/mathutil"
)

fmt.Println(mathutil.Add(1, 2))
```

Alias a name when two packages would clash:

```go
import m "golanglearn/09-packages/mathutil"

m.Add(1, 2)
```

One folder is one package. Files in that folder see each other's unexported names.

## Generics

```go
func First[T any](items []T) (T, bool) {
	var zero T
	if len(items) == 0 {
		return zero, false
	}
	return items[0], true
}

name, ok := First([]string{"ada"})
```

`T` is the type parameter. `any` means no constraint.

## Concurrency syntax

```go
go doWork()                 // start a goroutine

messages := make(chan string)
go func() {
	messages <- "hi"        // send
}()
msg := <-messages           // receive

select {
case msg := <-messages:
	fmt.Println(msg)
case <-ctx.Done():
	return ctx.Err()
}
```

## Syntax limits

- Structs and methods group data and behavior. There is no class inheritance.
- Failure is an `error` return value. `panic` is for bugs, not for ordinary failures.
- Build strings with `fmt.Sprintf` or concatenation.
- Check `nil` with `if` before you use a pointer, slice, or map that might be missing.
- `==` compares values.
- Choose between values with `if` / `else`. There is no conditional operator.
- Parameters have no default values. Check a zero value inside the function, or write a second function.
- Unset variables, missing map keys, and nil pointers use zero values.
- Walk a map with `for k, v := range myMap`.

## Order to practice

1. Copy a function from [03-functions.md](03-functions.md) and change the types.
2. Write a new `func` that returns `(result, error)`.
3. Call it from `main` and branch on `err`.
4. Move that function into another file in the same folder. Same package, so `main` can call it with no import.
