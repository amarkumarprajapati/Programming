# Structs, pointers, and methods

In the practice module, create `tasks.go` and put `package main` at the top. Files in the same package can use each other's declarations.

Add the following code below `package main` in `tasks.go`. A struct groups related fields in one value. A method is a function attached to a type.

```go
type Task struct {
    ID    int64
    Title string
    Done  bool
}

func (t *Task) Complete() {
    t.Done = true
}

func pending(tasks []Task) []Task {
    result := make([]Task, 0, len(tasks))
    for _, task := range tasks {
        if !task.Done {
            result = append(result, task)
        }
    }
    return result
}
```

Add these lines inside the existing `main` function, after the code that prints the task count.

```go
tasks := []Task{
	{ID: 1, Title: "Read"},
	{ID: 2, Title: "Practice"},
	{ID: 3, Title: "Review"},
}
tasks[0].Complete()
for _, task := range pending(tasks) {
	fmt.Println(task.Title)
}
```

Run `go run .`. After the task count, expect `Practice` and `Review` on their own lines. Slice indexes start at zero, so `tasks[0]` is the first task. The `*Task` receiver lets `Complete` update that task in place. If you update a slice element inside a loop, call `tasks[i].Complete()` using its index. The value returned by `range` is a copy of the element. Use `_` to discard a value such as the index in the printing loop.

**Practice.** Build an ID lookup map and a list sorted by ID using `sort.Slice`. Test with an empty list, duplicate IDs, and a title that contains non-ASCII characters.

Next lesson → [Interfaces and wrapped errors](02-Interfaces-and-Wrapped-Errors.md)
