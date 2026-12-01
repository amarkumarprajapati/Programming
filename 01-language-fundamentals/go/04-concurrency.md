# 04. Goroutines, channels, and cancellation

A goroutine runs a function concurrently. An unbuffered channel coordinates a sender and receiver. A buffered channel holds up to its capacity, then senders wait. The goroutine responsible for sending should coordinate channel closure after the last send. Use a mutex when several goroutines share mutable state. Never access a map concurrently with writes unless access is synchronized.

```go
func worker(ctx context.Context, jobs <-chan int64, run func(context.Context, int64)) {
    for {
        select {
        case <-ctx.Done():
            return
        case id, ok := <-jobs:
            if !ok || ctx.Err() != nil {
                return
            }
            run(ctx, id)
        }
    }
}
```

Import `context` for this worker. Let the caller launch a fixed number of workers and wait for them with a `sync.WaitGroup`. Call `Add` before launching each worker and defer `Done` inside it. Use a bounded jobs channel to limit pending work. The producer should select between sending a job and receiving `ctx.Done()`, so it can exit when the workers stop. Pass the context to the operation inside `run`, since canceling the context cannot interrupt an operation that ignores it.

Create a deadline with `context.WithTimeout` and defer the returned cancel function. In an HTTP handler, use the request context as the parent for service and database calls.

**Practice.** Run two workers that process ten IDs. Verify normal completion after the producer closes the channel. Then cancel while the queue is full and verify that the producer and both workers exit.
