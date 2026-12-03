# Your first Go program

Install a supported Go release from [Go downloads](https://go.dev/dl/). Open a terminal and run `go version`. It should print the installed version. Later HTTP examples require Go 1.22 or newer.

Create a folder for your practice code outside the study repository. In a terminal, go to the parent folder where you want to keep your project and run these commands. They work in Bash and PowerShell.

```text
mkdir go-task-tracker
cd go-task-tracker
go mod init example.com/tasktracker
```

The last command creates `go.mod`, which gives your project a name and lets Go manage its dependencies. Use this folder for the exercises that follow.

Create a file named `main.go` in that folder.

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, Go!")
}
```

- `package main` tells Go this package is an executable program.
- `import "fmt"` makes Go's formatting and printing package available.
- `func main()` defines the function Go runs first.
- `fmt.Println` prints the text inside the quotes and starts a new line.

Run `go run .` from the folder containing `go.mod`. The dot means the current directory.

```text
Hello, Go!
```

Change the greeting to `"Task tracker"` and add another `fmt.Println` that prints your first task. Run the program again and check the order of the two lines.

Next lesson → [Variables and types](02-Variables-and-Types.md)
