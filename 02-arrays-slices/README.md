# Tutorial 2: Arrays & Slices

## Overview
Arrays and slices are used to store collections of data. Arrays have a fixed length, while slices are dynamic and flexible.

## Arrays

### Declaration and Initialization

```go
// Declare with fixed size
var numbers [5]int  // Array of 5 integers (zero values: 0)

// Declare and initialize
var colors [3]string = [3]string{"red", "green", "blue"}

// Short declaration with initialization
fruits := [3]string{"apple", "banana", "orange"}

// Let compiler determine size
items := [...]int{10, 20, 30, 40}  // size is 4
```

### Accessing Array Elements

```go
colors := [3]string{"red", "green", "blue"}

// Access by index (0-based)
fmt.Println(colors[0])  // red
fmt.Println(colors[1])  // green

// Modify element
colors[2] = "yellow"

// Get length
fmt.Println(len(colors))  // 3

// Iterate through array
for i := 0; i < len(colors); i++ {
    fmt.Println(colors[i])
}

// Iterate with range
for index, value := range colors {
    fmt.Printf("%d: %s\n", index, value)
}
```

## Slices

Slices are more flexible than arrays. They can grow and shrink dynamically.

### Declaration and Initialization

```go
// Declare a slice (no size)
var numbers []int

// Initialize with values
colors := []string{"red", "green", "blue"}

// Using make function
numbers := make([]int, 5)           // length 5, capacity 5
numbers := make([]int, 3, 10)       // length 3, capacity 10

// From array
arr := [5]int{1, 2, 3, 4, 5}
slice := arr[1:4]  // slice contains {2, 3, 4}
```

### Slice Operations

```go
numbers := []int{1, 2, 3, 4, 5}

// Length and capacity
fmt.Println(len(numbers))      // 5
fmt.Println(cap(numbers))      // 5

// Slicing
fmt.Println(numbers[1:3])      // [2 3]
fmt.Println(numbers[:2])       // [1 2]
fmt.Println(numbers[2:])       // [3 4 5]

// Append to slice
numbers = append(numbers, 6)   // [1 2 3 4 5 6]

// Append multiple values
numbers = append(numbers, 7, 8, 9)

// Append from another slice
more := []int{10, 11}
numbers = append(numbers, more...)

// Copy slice
newSlice := make([]int, len(numbers))
copy(newSlice, numbers)
```

### Iterating Slices

```go
fruits := []string{"apple", "banana", "orange"}

// With index
for i, fruit := range fruits {
    fmt.Printf("%d: %s\n", i, fruit)
}

// Without index
for _, fruit := range fruits {
    fmt.Println(fruit)
}
```

## Common Patterns

### Finding Element in Slice
```go
func contains(slice []int, item int) bool {
    for _, v := range slice {
        if v == item {
            return true
        }
    }
    return false
}
```

### Filtering Slice
```go
func filterEven(numbers []int) []int {
    var result []int
    for _, num := range numbers {
        if num%2 == 0 {
            result = append(result, num)
        }
    }
    return result
}
```

### Finding Index
```go
func indexOf(slice []string, item string) int {
    for i, v := range slice {
        if v == item {
            return i
        }
    }
    return -1
}
```

## Key Differences: Arrays vs Slices

| Feature | Array | Slice |
|---------|-------|-------|
| Size | Fixed | Dynamic |
| Declaration | `[size]Type` | `[]Type` |
| Length | Cannot change | Can grow |
| Passed by | Copy | Reference |
| Make | Not needed | Can use `make` |
| Append | Cannot | Can use `append` |

## Memory & Performance

- **Arrays**: Stack allocated (when size is fixed)
- **Slices**: Consist of pointer, length, capacity; efficient for dynamic data

## 📝 Exercises

1. Create an array of 5 numbers and print each
2. Create a slice, append elements, and print
3. Write a function to find the maximum value in a slice
4. Write a function to reverse a slice
5. Use slicing to get subsets: first 3 elements, last 2 elements, middle elements

Next: [Maps](../03-maps/README.md)
