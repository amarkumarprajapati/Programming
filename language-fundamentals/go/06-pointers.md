# 6. Pointers

A pointer is the address of a value. Passing an `int` copies it. Passing a pointer lets the function change the caller's variable.

| Syntax | Meaning |
| --- | --- |
| `&x` | address of `x` |
| `*p` | value stored at `p` |
| `*T` | type "pointer to T" |

`*int` means "pointer to an int". `*n` reaches the caller's variable.

`nil` is the zero pointer. Dereferencing `nil` panics, so check first when a pointer might be missing.

```go
package main

import "fmt"

func bumpCopy(n int) {
	n++
}

func bumpPtr(n *int) {
	*n++
}

func main() {
	x := 10
	bumpCopy(x)
	fmt.Println("after copy", x) // still 10

	bumpPtr(&x)
	fmt.Println("after pointer", x) // 11

	var p *int
	if p == nil {
		fmt.Println("p is nil")
	}
}
```

Output:

```text
after copy 10
after pointer 11
p is nil
```
