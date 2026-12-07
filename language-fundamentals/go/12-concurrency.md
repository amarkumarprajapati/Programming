# 12. Goroutines and channels

Functions run until they return. To do work alongside the caller, start a goroutine with the `go` keyword. Channels pass values between goroutines. A goroutine is lighter than an operating-system thread.

An unbuffered channel waits: a send does not finish until someone receives.

`WaitGroup` waits until every job calls `Done`.

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	messages := make(chan string)

	go func() {
		messages <- "hello from a goroutine"
	}()

	msg := <-messages
	fmt.Println(msg)

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(20 * time.Millisecond)
			fmt.Println("job", i)
		}()
	}
	wg.Wait()
	fmt.Println("all jobs done")
}
```

The three jobs can print in any order. One possible output:

```text
hello from a goroutine
job 3
job 1
job 2
all jobs done
```
