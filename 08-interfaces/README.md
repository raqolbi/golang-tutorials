# Tutorial 8: Interfaces

## Overview
Interfaces define a contract of methods. They enable polymorphism and allow writing flexible, loosely-coupled code.

## Interface Declaration

### Basic Interface
```go
type Reader interface {
    Read() string
}

type Writer interface {
    Write(data string)
}
```

### Multiple Methods
```go
type ReadWriter interface {
    Read() string
    Write(data string)
}
```

## Implementing Interfaces

In Golang, types implement interfaces **implicitly** (no explicit "implements" keyword):

```go
type File struct {
    Name string
}

// Implement Reader interface
func (f File) Read() string {
    return "Reading from " + f.Name
}

// Implement Writer interface
func (f File) Write(data string) {
    fmt.Println("Writing to " + f.Name + ": " + data)
}

// Now File implements both Reader and Writer interfaces
```

## Using Interfaces

### Function Parameters
```go
func display(r Reader) {
    fmt.Println(r.Read())
}

file := File{Name: "data.txt"}
display(file)  // File implements Reader
```

### Polymorphism
```go
type MemoryBuffer struct {
    Data string
}

func (m MemoryBuffer) Read() string {
    return "Reading from memory: " + m.Data
}

func (m MemoryBuffer) Write(data string) {
    m.Data = data
}

func processData(rw ReadWriter) {
    rw.Write("Hello")
    fmt.Println(rw.Read())
}

processData(file)           // Works with File
processData(MemoryBuffer{}) // Also works with MemoryBuffer
```

## Empty Interface

The empty interface `interface{}` can hold any type:

```go
var x interface{}

x = 5
x = "hello"
x = []int{1, 2, 3}
x = Circle{Radius: 5}

fmt.Println(x)
```

## Type Assertion

### Basic Type Assertion
```go
var x interface{} = 5

value, ok := x.(int)
if ok {
    fmt.Println("x is int:", value)
} else {
    fmt.Println("x is not int")
}
```

### Without Check (Panic if Wrong)
```go
value := x.(int)  // Panics if x is not int
```

### Type Switch
```go
var x interface{} = "hello"

switch value := x.(type) {
case int:
    fmt.Println("int:", value)
case string:
    fmt.Println("string:", value)
case []int:
    fmt.Println("[]int:", value)
default:
    fmt.Println("unknown type")
}
```

## Common Standard Library Interfaces

### io.Reader
```go
type Reader interface {
    Read(p []byte) (n int, err error)
}
```

### io.Writer
```go
type Writer interface {
    Write(p []byte) (n int, err error)
}
```

### fmt.Stringer
```go
type Stringer interface {
    String() string
}
```

### error
```go
type error interface {
    Error() string
}
```

## Interface Composition

```go
type Reader interface {
    Read() string
}

type Writer interface {
    Write(data string)
}

type ReadWriter interface {
    Reader
    Writer
}
```

## Satisfying Multiple Interfaces

```go
type Logger struct {
    Name string
}

func (l Logger) Read() string {
    return "Log: " + l.Name
}

func (l Logger) Write(data string) {
    fmt.Println("Logging: " + data)
}

// Logger satisfies both Reader and Writer
var r Reader = Logger{}
var w Writer = Logger{}
var rw ReadWriter = Logger{}
```

## Interface as Function Return Type

```go
func createReader() Reader {
    return File{Name: "test.txt"}
}

func createWriter() Writer {
    return MemoryBuffer{}
}
```

## Zero Value of Interface

```go
var r Reader
fmt.Println(r == nil)  // true

r = File{Name: "test.txt"}
fmt.Println(r == nil)  // false
```

## Checking Type with Interface

```go
func process(x interface{}) {
    if file, ok := x.(File); ok {
        fmt.Println("File:", file.Name)
    } else if buf, ok := x.(MemoryBuffer); ok {
        fmt.Println("Buffer:", buf.Data)
    }
}
```

## Best Practices

✅ Define small, focused interfaces (1-3 methods)  
✅ Accept interfaces, return concrete types  
✅ Use interface{} sparingly  
✅ Use type assertion with ok check  
✅ Name interfaces with "-er" suffix (Reader, Writer)  
✅ Document interface contracts  

## Common Interface Patterns

### Mock Objects for Testing
```go
type MockReader struct {
    Data string
}

func (m MockReader) Read() string {
    return m.Data
}

// Can be used wherever Reader is expected
```

### Adapter Pattern
```go
type OldSystem struct{}

func (o OldSystem) LegacyRead() string { return "legacy" }

type Adapter struct {
    Old OldSystem
}

func (a Adapter) Read() string {
    return a.Old.LegacyRead()
}
```

## 📝 Exercises

1. Create Shape interface with Area() method; implement with Circle and Rectangle
2. Create Reader and Writer interfaces; implement with both File and Memory types
3. Write a generic function that works with any type using empty interface
4. Use type switch with different types
5. Create an interface for Database operations

Next: [Error Handling](../09-error-handling/README.md)
