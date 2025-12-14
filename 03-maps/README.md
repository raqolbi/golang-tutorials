# Tutorial 3: Maps

## Overview
Maps are key-value data structures, similar to dictionaries or hash maps in other languages.

## Map Declaration and Initialization

### Basic Declaration
```go
// Declare empty map (nil)
var person map[string]string

// Declare and initialize using make
person := make(map[string]string)

// Declare and initialize with values
person := map[string]string{
    "name": "John",
    "city": "New York",
}

// Multiple types
scores := map[string]int{
    "Alice": 90,
    "Bob":   85,
    "Charlie": 95,
}

ages := map[string]int{
    "Alice": 25,
    "Bob":   30,
}
```

## Map Operations

### Adding and Modifying Values
```go
person := make(map[string]string)

// Add/modify key-value pairs
person["name"] = "Alice"
person["email"] = "alice@example.com"
person["city"] = "San Francisco"

person["city"] = "Los Angeles"  // Modify existing
```

### Accessing Values
```go
person := map[string]string{
    "name": "Bob",
    "email": "bob@example.com",
}

// Get value
name := person["name"]
fmt.Println(name)  // Bob

// Accessing non-existent key returns zero value
unknown := person["age"]  // empty string for map[string]string

// Check if key exists
value, ok := person["name"]
if ok {
    fmt.Println("Found:", value)
}

// Check if key doesn't exist
if email, exists := person["phone"]; exists {
    fmt.Println("Phone:", email)
} else {
    fmt.Println("Phone not found")
}
```

### Deleting Keys
```go
person := map[string]string{
    "name": "Charlie",
    "email": "charlie@example.com",
    "phone": "123-456-7890",
}

delete(person, "phone")  // Remove phone key
```

### Length
```go
scores := map[string]int{
    "Alice": 90,
    "Bob": 85,
}

fmt.Println(len(scores))  // 2
```

### Iterating Maps
```go
person := map[string]string{
    "name": "David",
    "city": "Boston",
    "job": "Engineer",
}

// Iterate all keys and values
for key, value := range person {
    fmt.Printf("%s: %s\n", key, value)
}

// Iterate only keys
for key := range person {
    fmt.Println(key)
}

// Iterate only values
for _, value := range person {
    fmt.Println(value)
}
```

## Map with Different Types

```go
// Map with int keys
frequencies := map[int]int{
    1: 5,
    2: 10,
    3: 3,
}

// Map with struct values
type User struct {
    Name string
    Age  int
}

users := map[string]User{
    "user1": {Name: "Alice", Age: 25},
    "user2": {Name: "Bob", Age: 30},
}

// Access struct field
fmt.Println(users["user1"].Name)  // Alice
```

## Nested Maps

```go
// Map of maps
contacts := make(map[string]map[string]string)

contacts["person1"] = make(map[string]string)
contacts["person1"]["email"] = "p1@example.com"
contacts["person1"]["phone"] = "123-456"

contacts["person2"] = map[string]string{
    "email": "p2@example.com",
    "phone": "789-012",
}

// Access nested value
fmt.Println(contacts["person1"]["email"])  // p1@example.com
```

## Common Patterns

### Count Occurrences
```go
func countFrequency(words []string) map[string]int {
    freq := make(map[string]int)
    for _, word := range words {
        freq[word]++
    }
    return freq
}
```

### Check if All Keys Exist
```go
requiredKeys := []string{"name", "email", "phone"}
person := map[string]string{
    "name": "John",
    "email": "john@example.com",
}

func hasAllKeys(m map[string]string, keys []string) bool {
    for _, key := range keys {
        if _, exists := m[key]; !exists {
            return false
        }
    }
    return true
}
```

### Filter Map
```go
func filterMap(m map[string]int, minValue int) map[string]int {
    result := make(map[string]int)
    for key, value := range m {
        if value >= minValue {
            result[key] = value
        }
    }
    return result
}
```

## Important Notes

⚠️ **Maps are NOT ordered** - iteration order is random each time

⚠️ **Zero value is nil** - declare with `make()` before adding values

⚠️ **Keys must be comparable** - cannot use slices or maps as keys

✅ **Maps are reference types** - passing to functions modifies original

## 📝 Exercises

1. Create a map to store student grades and calculate average
2. Write a function to count word frequency in a sentence
3. Create a phone book with name->phone mapping
4. Write a function to merge two maps
5. Create a cache system using nested maps

Next: [Conditions & Loops](../04-conditions-loops/README.md)
