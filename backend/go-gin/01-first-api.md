# 01. Routes, path parameters, and JSON validation

Install a supported Go release, then create a module in a new practice directory.

```powershell
New-Item -ItemType Directory gin-task-api
Set-Location gin-task-api
go mod init example.com/gin-task-api
go get github.com/gin-gonic/gin
```

Create `main.go`. The POST route validates the proposed title and echoes it. You'll add storage in chapter 2.

```go
package main

import (
    "log"
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
)

type createTaskRequest struct {
    Title string `json:"title" binding:"required,max=120"`
}

func newRouter() *gin.Engine {
    router := gin.Default()
    router.GET("/healthz", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })

    tasks := router.Group("/api/v1/tasks")
    tasks.GET("/:id", func(c *gin.Context) {
        id, err := strconv.ParseInt(c.Param("id"), 10, 64)
        if err != nil || id < 1 {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID"})
            return
        }
        c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
    })
    tasks.POST("", func(c *gin.Context) {
        c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
        var input createTaskRequest
        if err := c.ShouldBindJSON(&input); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "title must contain 1 to 120 characters"})
            return
        }
        title := strings.TrimSpace(input.Title)
        if title == "" {
            c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be blank"})
            return
        }
        c.JSON(http.StatusOK, gin.H{"title": title})
    })
    return router
}

func main() {
    if err := newRouter().Run("127.0.0.1:8080"); err != nil {
        log.Fatal(err)
    }
}
```

Run `go fmt ./...` and `go run .`. In another PowerShell window, send these requests.

```powershell
Invoke-RestMethod http://127.0.0.1:8080/healthz
Invoke-RestMethod http://127.0.0.1:8080/api/v1/tasks -Method Post -ContentType application/json -Body (@{title='Learn Gin'} | ConvertTo-Json)
```

**Practice.** Try a blank title and a nonnumeric ID. Expect a 400 response in both cases. Try a positive ID and expect 404 until a store is connected.

[Gin request binding and validation](https://gin-gonic.com/en/docs/binding/binding-and-validation/)
