# 15. Patterns for real services

1. **context:** deadlines and cancellation.
2. **select:** wait on several channels at once.
3. **embedding:** reuse fields and methods by nesting a struct.
4. **worker pool:** a fixed number of goroutines pulling jobs from a channel.

`User` fields and methods are promoted onto `Admin`. `admin.Name` and `admin.Label()` work as if `Admin` declared them.

`context.WithTimeout` cancels work when time runs out. Calling `cancel()` stops it sooner. `select` takes whichever channel is ready first.

`runPool` starts `n` workers. Jobs go in, squares come out. Closing `jobs` ends each worker's `range` loop. The squares can arrive in any order.

```go
package main

import (
	"context"
	"fmt"
	"time"
)

type User struct {
	Name string
}

func (u User) Label() string {
	return "user " + u.Name
}

type Admin struct {
	User
	Level int
}

func main() {
	admin := Admin{User: User{Name: "Ada"}, Level: 1}
	fmt.Println(admin.Label(), "level", admin.Level)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	select {
	case <-time.After(200 * time.Millisecond):
		fmt.Println("slow work finished")
	case <-ctx.Done():
		fmt.Println("stopped:", ctx.Err())
	}

	results := runPool(3, []int{1, 2, 3, 4, 5})
	fmt.Println("squares", results)
}

func runPool(workers int, nums []int) []int {
	jobs := make(chan int)
	out := make(chan int)

	for w := 0; w < workers; w++ {
		go func() {
			for n := range jobs {
				out <- n * n
			}
		}()
	}

	go func() {
		for _, n := range nums {
			jobs <- n
		}
		close(jobs)
	}()

	squares := make([]int, 0, len(nums))
	for i := 0; i < len(nums); i++ {
		squares = append(squares, <-out)
	}
	return squares
}
```

Output starts with:

```text
user Ada level 1
stopped: context deadline exceeded
squares [1 4 9 16 25]
```

The numbers in `squares` are `1`, `4`, `9`, `16`, and `25`, in whatever order the workers finish.
