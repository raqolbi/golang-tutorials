# Tutorial 10: Pointers

## Overview
Pointers hold memory addresses of variables. They allow you to reference and modify variables indirectly.

## Pointer Basics

### Creating Pointers
```go
x := 10
ptr := &x  // Address-of operator &

fmt.Println(x)    // 10
fmt.Println(ptr)  // 0xc0000140a0 (memory address)
fmt.Println(*ptr) // 10 (dereference operator *)
```

### Modifying Through Pointer
```go
x := 10
ptr := &x

*ptr = 20  // Modify value through pointer
fmt.Println(x)   // 20
fmt.Println(*ptr) // 20
```

## Pointer Types

```go
var ptr *int       // Pointer to int
var strPtr *string // Pointer to string
var arrPtr *[5]int // Pointer to array

// nil pointer (not initialized)
var p *int
fmt.Println(p == nil)  // true
```

## Pointer Zero Value

```go
var ptr *int
fmt.Println(ptr == nil)  // true
```

## Pointers and Functions

### Pass by Reference
```go
func increment(ptr *int) {
    *ptr++
}

x := 5
increment(&x)
fmt.Println(x)  // 6
```

### Return Pointer
```go
func createValue() *int {
    x := 10
    return &x  // Valid in Go (escapes to heap)
}

ptr := createValue()
fmt.Println(*ptr)  // 10
```

## Pointers to Structs

```go
type Person struct {
    Name string
    Age  int
}

person := Person{Name: "John", Age: 30}
ptr := &person

// Both are equivalent
fmt.Println(ptr.Name)
fmt.Println((*ptr).Name)

// Modify through pointer
ptr.Age = 31
```

## Pointer Receivers in Methods

```go
type Counter struct {
    Value int
}

// Value receiver - doesn't modify original
func (c Counter) Increment() {
    c.Value++
}

// Pointer receiver - modifies original
func (c *Counter) IncrementPtr() {
    c.Value++
}

counter := Counter{Value: 0}
counter.Increment()
fmt.Println(counter.Value)  // 0

counter.IncrementPtr()
fmt.Println(counter.Value)  // 1
```

## Slice Headers

Slices already contain a pointer, so passing them is efficient:

```go
func modifySlice(s []int) {
    s[0] = 999  // Modifies original
}

nums := []int{1, 2, 3}
modifySlice(nums)
fmt.Println(nums)  // [999 2 3]
```

## Map and Channel Pointers

```go
// Maps and channels are already reference types
m := make(map[string]int)
m["key"] = 42
// No need to use pointers typically
```

## Pointer Arithmetic (Not Supported)

```go
// Golang does NOT support pointer arithmetic
ptr := &x
ptr++  // Compile error
```

## When to Use Pointers

✅ **Use pointers when:**
- Function needs to modify the argument
- You want to avoid copying large structures
- Implementing methods that modify receiver
- Building linked structures (trees, graphs)
- Working with functions expecting pointers

❌ **Avoid pointers when:**
- Passing small values (int, string, bool)
- Not modifying the value
- Parameter is a slice or map
- Writing simple utility functions

## Memory and Performance

```go
// Value copy - inefficient for large struct
func processLarge(s LargeStruct) {}

// Reference - efficient
func processLarge(s *LargeStruct) {}
```

## Dangling Pointers Prevention

Golang's garbage collection prevents dangling pointers:

```go
func getPtr() *int {
    x := 10
    return &x  // Safe - x moves to heap
}
```

## 📝 Exercises

1. Create functions that modify values through pointers
2. Work with pointers to structs
3. Implement methods with pointer receivers
4. Compare value vs pointer receiver behavior
5. Pass struct pointers to functions

Next: [Goroutines & Channels](../11-goroutines-channels/README.md)
