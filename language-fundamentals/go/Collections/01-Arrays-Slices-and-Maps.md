# Arrays, slices, and maps

Go offers several ways to group tasks.

- An array such as `[2]string{"Read", "Practice"}` contains exactly two strings.
- A slice such as `[]string{"Read", "Practice"}` can grow. Use `titles = append(titles, "Review")` to add to a slice named `titles`.
- A map such as `map[int]string{1: "Read", 2: "Practice"}` looks up values by key. Here the keys are task IDs.

Use arrays for fixed-length values and slices for variable-length sequences. A slice describes part of an array. Slices can share storage, and `append` can allocate a new array, so keep its returned slice. Use `copy` when you need an independent backing array. A map's iteration order is unspecified. Use `value, ok := items[id]` to distinguish a missing key from a stored zero value.

**Practice.** Create a slice of task titles. Append one title and print the new length with `len`. Create a map from task ID to title and check whether an ID is present using `title, ok := titlesByID[id]`.

Next lesson → [Strings, bytes, and runes](02-Strings-Bytes-and-Runes.md)
