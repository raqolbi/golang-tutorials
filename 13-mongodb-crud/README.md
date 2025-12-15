# Tutorial 13: RESTful API with MongoDB CRUD

## Overview
Build a production-ready REST API using Go and MongoDB. This tutorial covers database connections, CRUD operations, error handling, validation, and structured JSON responses.

## Prerequisites
- MongoDB installed and running on `localhost:27017`
- MongoDB Go driver: `go get go.mongodb.org/mongo-driver`

## Database Setup

### Connection
```go
import (
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

func connectDatabase() error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
    if err != nil {
        return err
    }

    // Verify connection
    err = client.Ping(ctx, nil)
    if err != nil {
        return err
    }

    return nil
}
```

### Collections
```go
db := client.Database("tutorial_db")
usersCollection := db.Collection("users")
```

## Data Models

### Struct with MongoDB Tags
```go
type User struct {
    ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
    Name      string             `bson:"name" json:"name"`
    Email     string             `bson:"email" json:"email"`
    Age       int                `bson:"age" json:"age"`
    CreatedAt time.Time          `bson:"created_at" json:"created_at,omitempty"`
    UpdatedAt time.Time          `bson:"updated_at" json:"updated_at,omitempty"`
}
```

**BSON Tags**:
- `bson:"field_name"` - Maps Go field to MongoDB document field
- `omitempty` - Omits field if empty
- `_id` - MongoDB's primary key

## CRUD Operations

### Create (INSERT)
```go
func createUserHandler(w http.ResponseWriter, r *http.Request) {
    var user User
    json.NewDecoder(r.Body).Decode(&user)

    user.ID = primitive.NewObjectID()
    user.CreatedAt = time.Now()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    result, err := usersCollection.InsertOne(ctx, user)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // result.InsertedID contains the ObjectID
}
```

### Read (FIND)
```go
// Get single document
var user User
err := usersCollection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)

// Get multiple documents
cursor, err := usersCollection.Find(ctx, bson.M{})
var users []User
cursor.All(ctx, &users)
```

### Update
```go
result, err := usersCollection.UpdateOne(
    ctx,
    bson.M{"_id": id},
    bson.M{"$set": updatedUser},
)
```

### Delete
```go
result, err := usersCollection.DeleteOne(ctx, bson.M{"_id": id})
```

## Query Filters (BSON)

### Operators
```go
// Equality
bson.M{"name": "John"}

// Greater than
bson.M{"age": bson.M{"$gt": 18}}

// Less than
bson.M{"price": bson.M{"$lt": 100}}

// In array
bson.M{"status": bson.M{"$in": bson.A{"active", "pending"}}}

// Multiple conditions (AND)
bson.M{"age": bson.M{"$gt": 18}, "status": "active"}
```

## Error Handling

### Standard Response Format
```go
type ErrorResponse struct {
    Status  string `json:"status"`
    Message string `json:"message"`
    Error   string `json:"error"`
}

func respondError(w http.ResponseWriter, statusCode int, message, err string) {
    w.WriteHeader(statusCode)
    response := ErrorResponse{
        Status:  "error",
        Message: message,
        Error:   err,
    }
    json.NewEncoder(w).Encode(response)
}
```

### Common Errors
```go
// No document found
if err == mongo.ErrNoDocuments {
    respondError(w, http.StatusNotFound, "User not found", "")
}

// Validation error
if user.Name == "" {
    respondError(w, http.StatusBadRequest, "Validation failed", "name is required")
}
```

## Running the API

### Installation
```bash
go mod init tutorial-13
go get go.mongodb.org/mongo-driver
```

### Start MongoDB
```bash
# macOS with Homebrew
brew services start mongodb-community

# Docker
docker run -d -p 27017:27017 --name mongodb mongo:latest
```

### Run the server
```bash
go run main.go
```

### Output
```
✓ Connected to MongoDB
Starting server on http://localhost:8080/api
```

## CURL Examples

### Create User
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "age": 30
  }'

# Response
{
  "status": "success",
  "message": "User created successfully",
  "data": {
    "id": "507f1f77bcf86cd799439011",
    "name": "John Doe",
    "email": "john@example.com",
    "age": 30,
    "created_at": "2025-12-14T10:30:00Z",
    "updated_at": "2025-12-14T10:30:00Z"
  }
}
```

### List Users
```bash
curl http://localhost:8080/api/users

# Response
{
  "status": "success",
  "message": "Users retrieved successfully",
  "data": [
    {
      "id": "507f1f77bcf86cd799439011",
      "name": "John Doe",
      "email": "john@example.com",
      "age": 30,
      "created_at": "2025-12-14T10:30:00Z",
      "updated_at": "2025-12-14T10:30:00Z"
    }
  ]
}
```

### Get User by ID
```bash
curl http://localhost:8080/api/users/507f1f77bcf86cd799439011
```

### Update User
```bash
curl -X PUT http://localhost:8080/api/users/507f1f77bcf86cd799439011 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "age": 31
  }'
```

### Delete User
```bash
curl -X DELETE http://localhost:8080/api/users/507f1f77bcf86cd799439011
```

### Create Product
```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop",
    "price": 999.99,
    "stock": 50
  }'
```

## ObjectID

MongoDB uses ObjectID as the primary key type:

```go
// Create new ObjectID
id := primitive.NewObjectID()

// Convert string to ObjectID
id, err := primitive.ObjectIDFromHex("507f1f77bcf86cd799439011")

// Convert ObjectID to string
idStr := id.Hex()
```

## Context & Timeouts

Always use context with timeouts for database operations:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

usersCollection.FindOne(ctx, bson.M{"_id": id})
```

This ensures operations don't hang indefinitely.

## Best Practices

1. **Always use contexts with timeouts** - Prevent hanging queries
2. **Validate input data** - Check before database operations
3. **Use consistent response formats** - Error and success responses
4. **Index frequently queried fields** - Improve query performance
5. **Handle errors explicitly** - Provide meaningful error messages
6. **Use ObjectID for primary keys** - MongoDB standard
7. **Implement CORS** - Allow cross-origin requests
8. **Log requests** - Use middleware for debugging

## Summary

This tutorial demonstrates:
- ✓ MongoDB connection and disconnection
- ✓ CRUD operations with proper error handling
- ✓ Data validation and structured responses
- ✓ RESTful API routes
- ✓ JSON encoding/decoding
- ✓ Context and timeout management
- ✓ ObjectID handling
