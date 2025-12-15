// ...existing code...
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ===== DATA MODELS =====
type Product struct {
    ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Name      string             `bson:"name" json:"name"`
    Price     float64            `bson:"price" json:"price"`
    Stock     int                `bson:"stock" json:"stock"`
    CreatedAt time.Time          `bson:"created_at" json:"created_at,omitempty"`
    UpdatedAt time.Time          `bson:"updated_at" json:"updated_at,omitempty"`
}

type User struct {
    ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Name      string             `bson:"name" json:"name"`
    Email     string             `bson:"email" json:"email"`
    Age       int                `bson:"age" json:"age"`
    CreatedAt time.Time          `bson:"created_at" json:"created_at,omitempty"`
    UpdatedAt time.Time          `bson:"updated_at" json:"updated_at,omitempty"`
}

// ===== RESPONSES =====
type SuccessResponse struct {
    Status  string      `json:"status"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

type ErrorResponse struct {
    Status  string `json:"status"`
    Message string `json:"message"`
    Error   string `json:"error,omitempty"`
}

func respondSuccess(w http.ResponseWriter, statusCode int, message string, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(SuccessResponse{
        Status:  "success",
        Message: message,
        Data:    data,
    })
}

func respondError(w http.ResponseWriter, statusCode int, message, err string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(ErrorResponse{
        Status:  "error",
        Message: message,
        Error:   err,
    })
}

// ===== DATABASE SETUP =====
var client *mongo.Client
var productsCollection *mongo.Collection
var usersCollection *mongo.Collection

func connectDatabase() error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    var err error
    clientOpts := options.Client().ApplyURI("mongodb://localhost:27017")
    client, err = mongo.Connect(ctx, clientOpts)
    if err != nil {
        return err
    }
    if err = client.Ping(ctx, nil); err != nil {
        return err
    }

    db := client.Database("tutorial_db")
    productsCollection = db.Collection("products")
    usersCollection = db.Collection("users")

    fmt.Println("✓ Connected to MongoDB")
    return nil
}

func disconnectDatabase() error {
    if client == nil {
        return nil
    }
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    return client.Disconnect(ctx)
}

// ===== MIDDLEWARE =====
func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusOK)
            return
        }
        next.ServeHTTP(w, r)
    })
}

func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Printf("[%s] %s %s\n", r.Method, r.URL.Path, r.RemoteAddr)
        next.ServeHTTP(w, r)
    })
}

// ===== HANDLERS (minimal stubs) =====
func homeHandler(w http.ResponseWriter, r *http.Request) {
    respondSuccess(w, http.StatusOK, "Welcome to MongoDB REST API", map[string]interface{}{
        "version": "1.0",
    })
}

func listProductsHandler(w http.ResponseWriter, r *http.Request) {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    cursor, err := productsCollection.Find(ctx, bson.M{})
    if err != nil {
        respondError(w, http.StatusInternalServerError, "Failed to fetch products", err.Error())
        return
    }
    defer cursor.Close(ctx)

    var products []Product
    if err := cursor.All(ctx, &products); err != nil {
        respondError(w, http.StatusInternalServerError, "Failed to decode products", err.Error())
        return
    }
    respondSuccess(w, http.StatusOK, "Products retrieved successfully", products)
}

func createProductHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        respondError(w, http.StatusMethodNotAllowed, "Method not allowed", "Use POST")
        return
    }
    var product Product
    if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
        respondError(w, http.StatusBadRequest, "Invalid JSON", err.Error())
        return
    }
    if product.Name == "" || product.Price < 0 || product.Stock < 0 {
        respondError(w, http.StatusBadRequest, "Validation failed", "name is required, price and stock must be non-negative")
        return
    }
    product.ID = primitive.NewObjectID()
    product.CreatedAt = time.Now()
    product.UpdatedAt = time.Now()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    res, err := productsCollection.InsertOne(ctx, product)
    if err != nil {
        respondError(w, http.StatusInternalServerError, "Failed to create product", err.Error())
        return
    }
    product.ID = res.InsertedID.(primitive.ObjectID)
    respondSuccess(w, http.StatusCreated, "Product created successfully", product)
}

// ===== ROUTING =====
func setupRoutes() *http.ServeMux {
    mux := http.NewServeMux()
    mux.HandleFunc("/api", homeHandler)
    mux.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodGet {
            listProductsHandler(w, r)
            return
        }
        if r.Method == http.MethodPost {
            createProductHandler(w, r)
            return
        }
        respondError(w, http.StatusMethodNotAllowed, "Method not allowed", "")
    })
    return mux
}

// ===== MAIN =====
func main() {
    if err := connectDatabase(); err != nil {
        log.Fatal("Failed to connect to MongoDB:", err)
    }
    defer func() {
        if err := disconnectDatabase(); err != nil {
            fmt.Fprintln(os.Stderr, "Error disconnecting MongoDB:", err)
        }
    }()

    mux := setupRoutes()
    handler := corsMiddleware(loggingMiddleware(mux))

    port := ":8080"
    fmt.Printf("Starting server on http://localhost%s/api\n", port)
    fmt.Println("Press Ctrl+C to stop...")
    if err := http.ListenAndServe(port, handler); err != nil {
        log.Fatal("Server error:", err)
    }
}