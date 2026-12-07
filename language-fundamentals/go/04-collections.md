# 4. Arrays, slices, and maps

## Start with a slice

A **slice** is a list that can grow. Choose one element type when you create it. A Go **array** has a fixed length. A **map** stores values by key.

| Task | Go |
| --- | --- |
| Create a slice | `names := []string{"Ada", "Lin"}` |
| Append a name | `names = append(names, "Grace")` |
| Read the first element | `names[0]` |
| Get the length | `len(names)` |
| Loop over the names | `for _, name := range names { ... }` |
| Create a map | `scores := map[string]int{"Ada": 10}` |

In `[]string`, empty brackets mean slice. In `[3]int`, the `3` means exactly three elements. Keep the result of `append` because it returns the updated slice. Indexing beyond the end panics, so check `len` before reading an index that might be missing.

```go
package main

import "fmt"

func main() {
	numbers := []int{2, 4}
	numbers = append(numbers, 6)

	for index, number := range numbers {
		fmt.Println(index, number)
	}
}
```

**Try it.** Append `8`, then sum the numbers in a second loop. You should get `20`. See [Go practice](PRACTICE.md) for examples of transforming, filtering, and summing a slice.

## More examples

Three collection types:

- **Array:** fixed length, rarely used directly. `[3]int` and `[4]int` are different types.
- **Slice:** the everyday list, backed by an array.
- **Map:** key/value collection.

`make` can allocate a slice with length 0 and room for more elements before the runtime needs a bigger backing array.

A slice expression is a view of the backing array. `names[1:3]` is index 1 inclusive through 3 exclusive.

A missing map key returns the zero value. `ok` tells you whether the key was present.

`range` walks slices, arrays, maps, and strings. On a slice, the two values are index and element.

`delete` removes a key.

```go
package main

import "fmt"

func main() {
	points := [3]int{10, 20, 30}
	fmt.Println("array", points, "len", len(points))

	names := make([]string, 0, 3)
	names = append(names, "ada", "lin", "grace")
	fmt.Println("slice", names, "len", len(names), "cap", cap(names))

	tail := names[1:3]
	fmt.Println("tail", tail)

	scores := map[string]int{
		"ada": 10,
		"lin": 8,
	}
	scores["grace"] = 9

	if s, ok := scores["ada"]; ok {
		fmt.Println("ada", s)
	}
	_, found := scores["unknown"]
	fmt.Println("unknown present?", found)

	for i, name := range names {
		fmt.Printf("%d %s score=%d\n", i, name, scores[name])
	}

	delete(scores, "lin")
	fmt.Println("after delete", scores)
}
```

Output:

```text
array [10 20 30] len 3
slice [ada lin grace] len 3 cap 3
tail [lin grace]
ada 10
unknown present? false
0 ada score=10
1 lin score=8
2 grace score=9
after delete map[ada:10 grace:9]
```
