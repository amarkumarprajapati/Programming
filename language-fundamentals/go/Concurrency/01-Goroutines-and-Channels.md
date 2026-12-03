# Goroutines and channels

A goroutine runs a function concurrently. An unbuffered channel coordinates a sender and receiver. A buffered channel holds up to its capacity, then senders wait. The goroutine responsible for sending should coordinate channel closure after the last send. Use a mutex when several goroutines share mutable state. Never access a map concurrently with writes unless access is synchronized.

Put this inside `main` to send a task ID from a goroutine.

```go
ids := make(chan int)
go func() {
	ids <- 1
}()
fmt.Println(<-ids)
```

The send and receive wait until both sides are ready. Receiving the ID also keeps `main` running until the goroutine sends it.

**Practice.** Send two IDs from the goroutine and receive both in `main`.

Next lesson → [Context and worker pools](02-Context-and-Worker-Pools.md)
