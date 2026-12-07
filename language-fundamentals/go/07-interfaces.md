# 7. Interfaces

An interface is a set of methods. Any type that has those methods implements the interface. There is no `implements` keyword.

Keep interfaces small. The standard library's `io.Reader` is one method: `Read`.

`send` accepts the interface, not a concrete type. `Email` and `SMS` both qualify because each has `Notify`.

```go
package main

import "fmt"

type Notifier interface {
	Notify(message string) string
}

type Email struct {
	Address string
}

func (e Email) Notify(message string) string {
	return "email to " + e.Address + ": " + message
}

type SMS struct {
	Number string
}

func (s SMS) Notify(message string) string {
	return "sms to " + s.Number + ": " + message
}

func send(n Notifier, message string) {
	fmt.Println(n.Notify(message))
}

func main() {
	send(Email{Address: "ada@example.com"}, "build passed")
	send(SMS{Number: "+15551212"}, "build passed")
}
```

Output:

```text
email to ada@example.com: build passed
sms to +15551212: build passed
```
