# Generics

A type parameter lets the same operation work on multiple types while preserving compile-time checks.

```go
func Contains[T comparable](values []T, search T) bool {
    for _, value := range values {
        if value == search {
            return true
        }
    }
    return false
}
```

Use generics when the behavior is the same across types and an interface when behavior varies across implementations.

**Practice.** Call `Contains` with a slice of integers and a slice of task titles.

Next lesson → [Your first test](../06-Testing/01-Your-First-Test.md)
