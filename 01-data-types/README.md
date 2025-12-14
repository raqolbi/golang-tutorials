# Tutorial 1: Data Types

## Overview
Golang has several basic data types that form the foundation of the language. Understanding these is crucial before moving to more complex topics.

## Basic Data Types

### 1. **Integer Types**
- `int`, `int8`, `int16`, `int32`, `int64` - signed integers
- `uint`, `uint8`, `uint16`, `uint32`, `uint64` - unsigned integers

```go
var age int = 25
var count uint = 100
var bigNumber int64 = 9223372036854775807
```

### 2. **Floating Point Types**
- `float32` - 32-bit floating point
- `float64` - 64-bit floating point (default for decimals)

```go
var price float64 = 19.99
var temperature float32 = 98.6
```

### 3. **String Type**
- Enclosed in double quotes
- Immutable (cannot be changed after creation)

```go
var name string = "John Doe"
message := "Hello, Golang!"
```

### 4. **Boolean Type**
- `true` or `false`
- Used in conditions

```go
var isActive bool = true
var completed bool = false
```

### 5. **Byte & Rune**
- `byte` - alias for uint8, represents ASCII character
- `rune` - alias for int32, represents Unicode character

```go
var char byte = 'A'        // ASCII
var emoji rune = '😀'      // Unicode
```

## Type Declarations

### Explicit Declaration
```go
var name string = "Alice"
var age int = 30
```

### Short Declaration (inside functions only)
```go
name := "Bob"
age := 25
```

### Multiple Declarations
```go
var (
    name string = "Charlie"
    age int = 35
    isActive bool = true
)
```

## Type Conversion

Golang requires explicit type conversion (no automatic conversion):

```go
var intValue int = 42
var floatValue float64 = float64(intValue)  // int to float64

var floatNum float64 = 3.14
var intNum int = int(floatNum)  // float64 to int (loses decimal)

var num int = 65
var char byte = byte(num)  // int to byte (character)
```

## String Conversion

Use the `strconv` package:

```go
import "strconv"

// String to int
str := "123"
num, err := strconv.Atoi(str)  // string to int

// String to other types
numInt64, _ := strconv.ParseInt("456", 10, 64)
numFloat, _ := strconv.ParseFloat("3.14", 64)

// Int/Float to string
s := strconv.Itoa(789)           // int to string
s := strconv.FormatFloat(3.14, 'f', 2, 64)  // float to string
```

## Constants

Use `const` for values that don't change:

```go
const Pi = 3.14159
const Greeting = "Welcome to Golang"
const MaxRetries = 5

// Typed constants
const Version string = "1.0"
const Port int = 8080
```

## Zero Values

Every variable has a default "zero value":

```go
var num int        // 0
var str string     // ""
var flag bool      // false
var ptr *int       // nil
```

## Summary Table

| Type | Example | Zero Value |
|------|---------|-----------|
| int | 42 | 0 |
| float64 | 3.14 | 0 |
| string | "hello" | "" |
| bool | true | false |
| byte | 'A' | 0 |
| rune | 'A' | 0 |

## 📝 Exercises

1. Create variables of each basic type and print them
2. Convert between different types
3. Create constants for common values
4. Experiment with type conversions (notice what happens with floats to ints)
5. Try string conversions with the strconv package

Next: [Arrays & Slices](../02-arrays-slices/README.md)
