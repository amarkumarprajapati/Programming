# 11. HTTP

Register handler functions on a mux, then serve with `http.ListenAndServe`.

`ListenAndServe` blocks. It returns only when the server stops.

After the server is running:

```bash
curl -s localhost:8080/health
curl -s localhost:8080/users
```

```go
package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /users", users)

	addr := ":8080"
	log.Println("listening on", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func users(w http.ResponseWriter, r *http.Request) {
	list := []User{
		{ID: 1, Name: "Ada"},
		{ID: 2, Name: "Lin"},
	}
	writeJSON(w, http.StatusOK, list)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("write json:", err)
	}
}
```

`GET /health` responds with:

```json
{"ok":true}
```

`GET /users` responds with:

```json
[{"id":1,"name":"Ada"},{"id":2,"name":"Lin"}]
```
