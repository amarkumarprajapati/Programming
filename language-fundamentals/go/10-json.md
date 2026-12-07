# 10. JSON

`encoding/json` encodes and decodes struct types. Field tags pick the JSON names.

Exported fields (capital letter) are the only ones that appear in JSON. `omitempty` drops a field when it is the zero value.

```go
package main

import (
	"encoding/json"
	"fmt"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
	secret string
}

func main() {
	raw := []byte(`{"id":1,"name":"Ada","email":"ada@example.com"}`)

	var user User
	if err := json.Unmarshal(raw, &user); err != nil {
		fmt.Println("decode:", err)
		return
	}
	user.secret = "not serialized"
	fmt.Printf("decoded %+v\n", user)

	out, err := json.Marshal(user)
	if err != nil {
		fmt.Println("encode:", err)
		return
	}
	fmt.Println(string(out))

	nameless := User{ID: 2, Name: "Lin"}
	out, err = json.Marshal(nameless)
	if err != nil {
		fmt.Println("encode:", err)
		return
	}
	fmt.Println(string(out))
}
```

Output:

```text
decoded {ID:1 Name:Ada Email:ada@example.com secret:not serialized}
{"id":1,"name":"Ada","email":"ada@example.com"}
{"id":2,"name":"Lin"}
```
