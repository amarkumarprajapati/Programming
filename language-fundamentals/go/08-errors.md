# 8. Errors

Functions return `error` as a normal value. `nil` means success. Check it at the call site.

Wrap an error with `%w` when you add context, so a higher caller can still recognize the original error.

A sentinel error is a package-level `error` value. Callers compare with `errors.Is`.

```go
package main

import (
	"errors"
	"fmt"
)

var errNotFound = errors.New("not found")

func findUser(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("find user %d: %w", id, errNotFound)
	}
	return "Ada", nil
}

func main() {
	name, err := findUser(1)
	if err != nil {
		fmt.Println("lookup failed:", err)
		return
	}
	fmt.Println("found", name)

	_, err = findUser(0)
	if err != nil {
		fmt.Println("lookup failed:", err)
		if errors.Is(err, errNotFound) {
			fmt.Println("caller can tell this was a missing user")
		}
	}
}
```

Output:

```text
found Ada
lookup failed: find user 0: not found
caller can tell this was a missing user
```
