# Tutorial 9: Error Handling

## Overview
Golang uses explicit error handling through the `error` interface instead of exceptions. This makes error handling clear and predictable.

## Error Interface

```go
type error interface {
    Error() string
}
```

The `error` is a built-in interface with a single method `Error()` that returns a string.

## Returning Errors

### Multiple Return Values
```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

result, err := divide(10, 2)
if err != nil {
    fmt.Println("Error:", err)
} else {
    fmt.Println("Result:", result)
}
```

### Checking for Errors
```go
if err != nil {
    // Handle error
    fmt.Println("Error occurred:", err)
    return  // or return err
}
// Continue with success case
```

## Creating Custom Errors

### Using errors.New()
```go
import "errors"

func validateEmail(email string) error {
    if len(email) == 0 {
        return errors.New("email cannot be empty")
    }
    return nil
}
```

### Using fmt.Errorf()
```go
import "fmt"

func parseAge(ageStr string) (int, error) {
    age, err := strconv.Atoi(ageStr)
    if err != nil {
        return 0, fmt.Errorf("invalid age format: %v", err)
    }
    return age, nil
}
```

### Custom Error Types
```go
type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("validation error in %s: %s", e.Field, e.Message)
}

func validateUser(name string) error {
    if len(name) == 0 {
        return ValidationError{Field: "name", Message: "cannot be empty"}
    }
    return nil
}

err := validateUser("")
if ve, ok := err.(ValidationError); ok {
    fmt.Println("Field:", ve.Field)
    fmt.Println("Message:", ve.Message)
}
```

## Error Wrapping

Wrap errors to provide context while preserving the original error:

```go
import "fmt"

func readConfig() error {
    err := readFile("config.json")
    if err != nil {
        return fmt.Errorf("failed to read config: %w", err)
    }
    return nil
}
```

### Unwrapping Errors
```go
import "errors"

err := readConfig()
originalErr := errors.Unwrap(err)

if errors.Is(err, os.ErrNotExist) {
    fmt.Println("File not found")
}

if errors.As(err, &myError) {
    fmt.Println("Found my error type")
}
```

## Defer and Error Cleanup

```go
func processFile(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer file.Close()  // Close even if error occurs

    // Process file
    return nil
}
```

## Error Handling Patterns

### Early Return Pattern
```go
func processData(data string) error {
    if len(data) == 0 {
        return errors.New("data cannot be empty")
    }
    
    if !isValid(data) {
        return errors.New("invalid data format")
    }
    
    // Process data
    return nil
}
```

### Error Propagation
```go
func orchestrate() error {
    err := step1()
    if err != nil {
        return fmt.Errorf("step1 failed: %w", err)
    }
    
    err = step2()
    if err != nil {
        return fmt.Errorf("step2 failed: %w", err)
    }
    
    return nil
}
```

### Error in Loop
```go
results := []string{"valid", "invalid", "valid"}

for i, result := range results {
    if err := validate(result); err != nil {
        fmt.Printf("Item %d failed: %v\n", i, err)
        continue  // or return err
    }
}
```

## Panic and Recover

Use only for truly exceptional situations:

```go
func safeDivide(a, b int) (result int) {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from panic:", r)
            result = 0
        }
    }()
    
    if b == 0 {
        panic("division by zero")
    }
    return a / b
}
```

## os.Exit with Errors

```go
func main() {
    if err := run(); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}

func run() error {
    // Main logic
    return nil
}
```

## Best Practices

✅ Always check errors (don't ignore them)  
✅ Wrap errors with context using `%w`  
✅ Use specific error types for common cases  
✅ Return errors, don't panic  
✅ Use sentinel errors for type checking  
✅ Document error conditions in comments  

## Common Error Types

```go
// Sentinel errors
var (
    ErrNotFound = errors.New("not found")
    ErrInvalid  = errors.New("invalid input")
)

// Type assertion with errors
if err == ErrNotFound {
    // Handle not found
}
```

## 📝 Exercises

1. Create a custom error type for validation errors
2. Write functions that return errors and handle them
3. Use error wrapping with context
4. Create sentinel errors for your application
5. Write error handling for file operations

Next: [Goroutines & Channels](../11-goroutines-channels/README.md)
