# Tutorial 12: Backend with Routes

## Overview
Build a complete REST API using Go's built-in `net/http` package. This demonstrates how to handle GET and POST requests, manage data, and create a functional backend.

## Basic HTTP Server

### Hello World
```go
package main

import (
    "fmt"
    "net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, "Hello, World!")
}

func main() {
    http.HandleFunc("/", helloHandler)
    http.ListenAndServe(":8080", nil)
}
```

## Request and Response

### Reading Request Data
```go
func getHandler(w http.ResponseWriter, r *http.Request) {
    // Method
    fmt.Println(r.Method)  // GET, POST, etc.
    
    // URL path
    fmt.Println(r.URL.Path)
    
    // Query parameters
    name := r.URL.Query().Get("name")
    
    // Headers
    contentType := r.Header.Get("Content-Type")
}
```

### Writing Response
```go
func responseHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, `{"status": "ok"}`)
}
```

## JSON Handling

### Decoding JSON Request
```go
import "encoding/json"

type User struct {
    Name  string `json:"name"`
    Email string `json:"email"`
    Age   int    `json:"age"`
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
    var user User
    
    json.NewDecoder(r.Body).Decode(&user)
    
    fmt.Printf("User: %s, %s, %d\n", user.Name, user.Email, user.Age)
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}
```

### Encoding JSON Response
```go
type Response struct {
    Status string `json:"status"`
    Data   interface{} `json:"data"`
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
    response := Response{
        Status: "success",
        Data: map[string]string{"message": "Hello"},
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}
```

## Routing Patterns

### Path Parameters
```go
http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/users/")
    fmt.Fprintf(w, "User ID: %s", id)
})
```

### Method-Based Routing
```go
func apiHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        getHandler(w, r)
    case http.MethodPost:
        postHandler(w, r)
    case http.MethodPut:
        putHandler(w, r)
    case http.MethodDelete:
        deleteHandler(w, r)
    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}
```

## Error Handling

```go
func getHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
        return
    }
    
    id := r.URL.Query().Get("id")
    if id == "" {
        http.Error(w, "ID parameter required", http.StatusBadRequest)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprintf(w, `{"id": "%s"}`, id)
}
```

## In-Memory Data Store

```go
var (
    users = make(map[int]User)
    nextID = 1
)

func createUser(w http.ResponseWriter, r *http.Request) {
    var user User
    json.NewDecoder(r.Body).Decode(&user)
    
    user.ID = nextID
    users[nextID] = user
    nextID++
    
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(user)
}

func getUser(w http.ResponseWriter, r *http.Request) {
    id, _ := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/users/"))
    
    user, exists := users[id]
    if !exists {
        http.Error(w, "User not found", http.StatusNotFound)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}
```

## Middleware

### Logging Middleware
```go
func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Printf("%s %s\n", r.Method, r.URL.Path)
        next.ServeHTTP(w, r)
    })
}

http.Handle("/api/", loggingMiddleware(http.HandlerFunc(apiHandler)))
```

### CORS Middleware
```go
func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
        next.ServeHTTP(w, r)
    })
}
```

## Complete Example Structure

```
project/
├── main.go
├── handlers/
│   ├── users.go
│   └── posts.go
├── models/
│   └── user.go
└── README.md
```

## Testing

```bash
# GET request
curl http://localhost:8080/users

# POST request
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John","email":"john@example.com"}'
```

## Best Practices

✅ Use JSON for API responses  
✅ Return appropriate HTTP status codes  
✅ Validate input data  
✅ Use interfaces for abstraction  
✅ Implement error handling  
✅ Document API endpoints  
✅ Use meaningful route names  
✅ Consider using a router package (gorilla/mux, gin, echo)

## Next Steps

After this tutorial, you can:
- Use frameworks like Gin or Echo for advanced features
- Implement database connectivity
- Add authentication and authorization
- Deploy to production
- Build microservices

## 📝 Exercises

1. Create GET /api/users endpoint
2. Create POST /api/users endpoint with JSON body
3. Create GET /api/users/{id} endpoint
4. Create PUT /api/users/{id} endpoint
5. Create DELETE /api/users/{id} endpoint
6. Add JSON validation
7. Implement error handling
8. Add logging middleware

Congratulations! You've completed the Golang learning path! 🎉
