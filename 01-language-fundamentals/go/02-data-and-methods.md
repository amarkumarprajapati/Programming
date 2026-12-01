# 02. Collections, structs, and methods

Use arrays for fixed-length values and slices for variable-length sequences. A slice describes part of an array. Slices can share storage, and `append` can allocate a new array, so keep its returned slice. Use `copy` when you need an independent backing array. A map's iteration order is unspecified. Use `value, ok := items[id]` to distinguish a missing key from a stored zero value.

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

Add this to your module under `package main` and call it with a slice of three tasks, one completed. Expect two pending tasks. Use a pointer receiver for `Complete` so it updates the original task. To update a slice element inside a loop, call `tasks[i].Complete()` using its index. The value returned by `range` is a copy of the element.

Strings contain bytes. Indexing a string reads a byte. Ranging over it decodes Unicode code points and returns byte offsets. Use `utf8.RuneCountInString` when a validation rule counts code points.

**Practice.** Build an ID lookup map and a list sorted by ID using `sort.Slice`. Test with an empty list, duplicate IDs, and a title that contains non-ASCII characters.
