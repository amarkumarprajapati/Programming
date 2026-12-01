# 09. Files, streaming, and tooling

Use io.Reader and io.Writer so file, HTTP, and in-memory code can share a data-processing function. For a large task export, encode one record at a time instead of accumulating the full result in memory. Check every write error and close resources in the caller that opened them.

```go
// This snippet uses encoding/json, io, and the Task type from chapter 2.
func writeTasks(dst io.Writer, tasks []Task) error {
    encoder := json.NewEncoder(dst)
    for _, task := range tasks {
        if err := encoder.Encode(task); err != nil {
            return err
        }
    }
    return nil
}
```

Each call to Encode writes one JSON value followed by a newline. For imports, loop with json.Decoder.Decode until io.EOF, and return other errors. For a line-based format with bufio.Scanner, check Scanner.Err after scanning and configure a larger token limit only when the input contract requires it.

**Practice.** Add an export command using the flag package. Test it with bytes.Buffer and an io.Writer that deliberately returns an error. For a command that replaces an existing export, write and close a temporary file before replacing the destination. Check the rename behavior on your target operating system.

Run go fmt, go vet, and go test before sharing a project. Commit go.mod and go.sum when adding dependencies and review changes from go mod tidy.
