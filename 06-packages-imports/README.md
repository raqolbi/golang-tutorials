# Tutorial 6: Packages & Imports

## Overview
Packages help organize code into reusable units. Every Golang file belongs to a package, and you can import functionality from other packages.

## Package Basics

### Package Declaration
```go
// Every file must start with package declaration
package main

// Or for library packages:
package mathutils
package models
```

### Main Package
```go
package main

func main() {
    // Entry point of executable
}
```

### Standard Library Packages
```go
import "fmt"       // Formatting and printing
import "strings"   // String operations
import "math"      // Mathematical functions
import "time"      // Time operations
```

## Importing Packages

### Single Import
```go
import "fmt"

fmt.Println("Hello")
```

### Multiple Imports
```go
import (
    "fmt"
    "strings"
    "math"
)
```

### Aliasing Imports
```go
import (
    "fmt"
    mymath "math"
)

fmt.Println("Hello")
mymath.Abs(-5)
```

### Blank Import (Side Effects)
```go
import (
    _ "database/sql/driver"
)
```

## Exported vs Unexported

### Exported (Public)
Must start with **uppercase** letter:

```go
// In mathutils/math.go
package mathutils

func Add(a, b int) int {
    return a + b
}

func Multiply(a, b int) int {
    return a * b
}
```

### Unexported (Private)
Must start with **lowercase** letter:

```go
// In mathutils/math.go
package mathutils

func helper() {
    // Private, cannot be imported
}
```

## Creating Custom Package

### Project Structure
```
myproject/
├── main.go
└── mathutils/
    ├── operations.go
    └── constants.go
```

### mathutils/operations.go
```go
package mathutils

// Exported function
func Add(a, b int) int {
    return a + b
}

// Unexported function (private)
func privateHelper() {
    // ...
}
```

### mathutils/constants.go
```go
package mathutils

// Exported constant
const Pi = 3.14159

// Unexported constant
const maxValue = 100
```

### main.go
```go
package main

import (
    "fmt"
    "myproject/mathutils"
)

func main() {
    result := mathutils.Add(5, 3)
    fmt.Println(result)
    fmt.Println(mathutils.Pi)
}
```

## Common Standard Library Packages

### fmt - Formatting
```go
import "fmt"

fmt.Println("text")
fmt.Printf("%d + %d = %d\n", 5, 3, 8)
fmt.Sprintf("formatted: %s", "text")
```

### strings - String Operations
```go
import "strings"

strings.Contains("hello", "ll")      // true
strings.ToUpper("hello")             // "HELLO"
strings.ToLower("HELLO")             // "hello"
strings.Split("a,b,c", ",")          // ["a" "b" "c"]
strings.Join([]string{"a","b"}, ",") // "a,b"
strings.TrimSpace("  hello  ")       // "hello"
```

### math - Mathematical Functions
```go
import "math"

math.Abs(-5.5)      // 5.5
math.Ceil(4.3)      // 5
math.Floor(4.7)     // 4
math.Max(5, 3)      // 5
math.Min(5, 3)      // 3
math.Sqrt(16)       // 4
math.Pow(2, 3)      // 8
```

### time - Time Operations
```go
import "time"

now := time.Now()
fmt.Println(now)

time.Sleep(1 * time.Second)

past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
duration := now.Sub(past)
fmt.Println(duration)
```

### strconv - String Conversion
```go
import "strconv"

num, _ := strconv.Atoi("123")
str := strconv.Itoa(456)
float, _ := strconv.ParseFloat("3.14", 64)
boolVal, _ := strconv.ParseBool("true")
```

### os - Operating System
```go
import "os"

args := os.Args  // Command line arguments
os.Exit(1)       // Exit program

file, _ := os.Open("file.txt")
defer file.Close()
```

### ioutil - File Operations (Deprecated, use os)
```go
import "os"

data, _ := os.ReadFile("file.txt")
str := string(data)

os.WriteFile("file.txt", []byte("content"), 0644)
```

## Best Practices

✅ Keep packages focused and single-responsibility  
✅ Use clear, descriptive package names  
✅ Export only what's necessary (minimize public API)  
✅ Document exported functions and types  
✅ Use meaningful file names  
✅ Avoid circular dependencies  

## 📝 Exercises

1. Create a package `calculator` with Add, Subtract, Multiply, Divide functions
2. Create a package `stringutils` with ToTitleCase, ReverseString functions
3. Import and use multiple standard library packages
4. Create constants in your custom package
5. Use alias for package names in imports

Next: [Structs & Methods](../07-structs-methods/README.md)
