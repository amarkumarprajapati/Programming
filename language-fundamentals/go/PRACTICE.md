# Go practice

## Transform, filter, and sum a slice

Use a `range` loop to double the numbers, collect the even numbers, and calculate the sum.

```go
package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4}
	doubled := []int{}
	evens := []int{}
	sum := 0

	for _, n := range numbers {
		doubled = append(doubled, n*2)
		if n%2 == 0 {
			evens = append(evens, n)
		}
		sum += n
	}

	fmt.Println(doubled) // [2 4 6 8]
	fmt.Println(evens)   // [2 4]
	fmt.Println(sum)     // 10
}
```

## Practice with a shopping list

1. Define an `Item` struct with `Name string` and `Price int`.
2. Create a `[]Item` containing two items priced at `5` and `7`. Add one more priced at `3` using `append`.
3. Write `func total(items []Item) int` and use `range` to add the prices. Call it from `main` and check that it returns `15`.
4. Add a `rename(name string)` method with an `*Item` receiver. Call `items[0].rename("bread")` and print `items[0].Name` to check the change.
