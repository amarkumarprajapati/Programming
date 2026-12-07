# 13. Generics

A type parameter in square brackets lets one function work for many types. `[T any]` means "any type". Add a constraint when the body needs operators or methods. Generics have been in the language since Go 1.18.

`any` is an alias for `interface{}`. `comparable` is a built-in constraint for types that support `==` and `!=`.

```go
package main

import "fmt"

func First[T any](items []T) (T, bool) {
	var zero T
	if len(items) == 0 {
		return zero, false
	}
	return items[0], true
}

func Contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func main() {
	name, ok := First([]string{"ada", "lin"})
	fmt.Println(name, ok)

	n, ok := First([]int{})
	fmt.Println("empty int slice", n, ok)

	fmt.Println("has lin?", Contains([]string{"ada", "lin"}, "lin"))
	fmt.Println("has 9?", Contains([]int{1, 2, 3}, 9))
}
```

Output:

```text
ada true
empty int slice 0 false
has lin? true
has 9? false
```
