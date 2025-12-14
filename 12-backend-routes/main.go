package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// ===== DATA MODELS =====

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

type Post struct {
	ID     int    `json:"id"`
	UserID int    `json:"user_id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ===== IN-MEMORY DATA STORE =====

var (
	users    = make(map[int]User)
	posts    = make(map[int]Post)
	userLock = sync.RWMutex{}
	postLock = sync.RWMutex{}
	nextUID  = 1
	nextPID  = 1
)

// ===== MIDDLEWARE =====

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[%s] %s %s\n", r.Method, r.RequestURI, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// ===== HANDLERS =====

// GET /api
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := Response{
		Status:  "ok",
		Message: "Welcome to User & Post API",
		Data: map[string]string{
			"version": "1.0",
			"endpoints": `GET /api, GET /api/users, POST /api/users, GET /api/users/:id, 
			             PUT /api/users/:id, DELETE /api/users/:id, 
			             GET /api/posts, POST /api/posts`,
		},
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GET /api/users - List all users
func listUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userLock.RLock()
	userList := make([]User, 0, len(users))
	for _, user := range users {
		userList = append(userList, user)
	}
	userLock.RUnlock()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status: "success",
		Data:   userList,
	})
}

// POST /api/users - Create new user
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user User

	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "Invalid JSON",
		})
		return
	}

	// Validate input
	if user.Name == "" || user.Email == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "Name and email are required",
		})
		return
	}

	userLock.Lock()
	user.ID = nextUID
	users[nextUID] = user
	nextUID++
	userLock.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "User created",
		Data:    user,
	})
}

// GET /api/users/:id - Get user by ID
func getUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "Invalid user ID",
		})
		return
	}

	userLock.RLock()
	user, exists := users[id]
	userLock.RUnlock()

	if !exists {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "User not found",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status: "success",
		Data:   user,
	})
}

// PUT /api/users/:id - Update user
func updateUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "Invalid user ID",
		})
		return
	}

	var user User
	json.NewDecoder(r.Body).Decode(&user)

	userLock.Lock()
	if _, exists := users[id]; !exists {
		userLock.Unlock()
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "User not found",
		})
		return
	}

	user.ID = id
	users[id] = user
	userLock.Unlock()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "User updated",
		Data:    user,
	})
}

// DELETE /api/users/:id - Delete user
func deleteUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "Invalid user ID",
		})
		return
	}

	userLock.Lock()
	if _, exists := users[id]; !exists {
		userLock.Unlock()
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "User not found",
		})
		return
	}

	delete(users, id)
	userLock.Unlock()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "User deleted",
	})
}

// GET /api/posts - List all posts
func listPostsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postLock.RLock()
	postList := make([]Post, 0, len(posts))
	for _, post := range posts {
		postList = append(postList, post)
	}
	postLock.RUnlock()

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(Response{
		Status: "success",
		Data:   postList,
	})
}

// POST /api/posts - Create new post
func createPostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var post Post

	err := json.NewDecoder(r.Body).Decode(&post)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "Invalid JSON",
		})
		return
	}

	// Validate input
	if post.Title == "" || post.Body == "" || post.UserID == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Response{
			Status: "error",
			Error:  "Title, body, and user_id are required",
		})
		return
	}

	postLock.Lock()
	post.ID = nextPID
	posts[nextPID] = post
	nextPID++
	postLock.Unlock()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(Response{
		Status:  "success",
		Message: "Post created",
		Data:    post,
	})
}

// ===== ROUTER =====

func registerRoutes() {
	// API root
	http.HandleFunc("/api", homeHandler)

	// User routes
	http.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			listUsersHandler(w, r)
		} else if r.Method == http.MethodPost {
			createUserHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// User by ID routes
	http.HandleFunc("/api/users/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/users/" {
			http.NotFound(w, r)
			return
		}

		switch r.Method {
		case http.MethodGet:
			getUserHandler(w, r)
		case http.MethodPut:
			updateUserHandler(w, r)
		case http.MethodDelete:
			deleteUserHandler(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Post routes
	http.HandleFunc("/api/posts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			listPostsHandler(w, r)
		} else if r.Method == http.MethodPost {
			createPostHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}

// ===== MAIN =====

func main() {
	// Register routes
	registerRoutes()

	// Add middleware
	http.Handle("/", corsMiddleware(loggingMiddleware(http.DefaultServeMux)))

	// Sample data
	users[1] = User{ID: 1, Name: "John Doe", Email: "john@example.com", Age: 30}
	users[2] = User{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Age: 28}
	nextUID = 3

	// Start server
	fmt.Println("🚀 Server starting on http://localhost:8080")
	fmt.Println("📚 API Documentation: http://localhost:8080/api")
	fmt.Println("\nTry:")
	fmt.Println("  GET http://localhost:8080/api/users")
	fmt.Println("  GET http://localhost:8080/api/users/1")
	fmt.Println("  POST http://localhost:8080/api/users")
	fmt.Println("  PUT http://localhost:8080/api/users/1")
	fmt.Println("  DELETE http://localhost:8080/api/users/1")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
