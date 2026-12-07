# 9. Packages and modules

`go.mod` names the module. The import path is the module path plus folders.

`package main` builds into a program. `package mathutil` is a library.

A name that starts with a capital letter is exported. `add` is visible only inside its package. `Add` is visible to importers.

## Library: package mathutil

```go
package mathutil

func Add(a, b int) int {
	return a + b
}

func clamp(n, min, max int) int {
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

func Clamp(n, min, max int) int {
	return clamp(n, min, max)
}
```

## Program that imports it

```go
package main

import (
	"fmt"

	"golanglearn/09-packages/mathutil"
)

func main() {
	fmt.Println("add", mathutil.Add(2, 40))
	fmt.Println("clamp", mathutil.Clamp(20, 0, 10))
}
```

Output:

```text
add 42
clamp 10
```
