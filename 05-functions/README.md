# Tutorial 5: Functions

## Overview
Functions are reusable blocks of code that perform specific tasks. Golang has first-class functions with flexible parameter and return options.

## Function Declaration

### Basic Function
```go
func greet() {
    fmt.Println("Hello, Golang!")
}

greet()  // Call the function
```

### Function with Parameters
```go
func add(a int, b int) {
    result := a + b
    fmt.Println(result)
}

add(5, 3)  // Output: 8
```

### Function with Return Value
```go
func multiply(a int, b int) int {
    return a * b
}

result := multiply(4, 5)
fmt.Println(result)  // 20
```

### Function with Multiple Return Values
```go
func divide(a int, b int) (int, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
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

### Named Return Values
```go
func rectangle(length, width int) (area, perimeter int) {
    area = length * width
    perimeter = 2 * (length + width)
    return  // Returns both variables
}

a, p := rectangle(5, 3)
fmt.Printf("Area: %d, Perimeter: %d\n", a, p)
```

### Blank Return
```go
func validateEmail(email string) (valid bool, message string) {
    if len(email) > 0 && contains(email, "@") {
        valid = true
        message = "Valid email"
        return
    }
    message = "Invalid email"
    return
}
```

## Parameters

### Multiple Parameters of Same Type
```go
func sum(a, b, c int) int {
    return a + b + c
}

result := sum(1, 2, 3)  // 6
```

### Different Parameter Types
```go
func printInfo(name string, age int, height float64) {
    fmt.Printf("%s is %d years old and %.2f cm tall\n", name, age, height)
}

printInfo("John", 25, 180.5)
```

### Variadic Functions (Variable Arguments)
```go
func sum(numbers ...int) int {
    total := 0
    for _, num := range numbers {
        total += num
    }
    return total
}

result1 := sum(1, 2, 3)        // 6
result2 := sum(1, 2, 3, 4, 5)  // 15

// Pass slice
nums := []int{1, 2, 3, 4}
result3 := sum(nums...)  // 10
```

### Parameters as Slices
```go
func average(numbers []int) float64 {
    if len(numbers) == 0 {
        return 0
    }
    sum := 0
    for _, num := range numbers {
        sum += num
    }
    return float64(sum) / float64(len(numbers))
}

avg := average([]int{10, 20, 30})  // 20
```

## Anonymous Functions (Closures)

```go
add := func(a, b int) int {
    return a + b
}

result := add(5, 3)  // 8
```

### Function as Variable
```go
var calculate func(int, int) int

calculate = func(a, b int) int {
    return a * b
}

result := calculate(4, 5)  // 20
```

### Anonymous Function Invoked Immediately
```go
result := func(a, b int) int {
    return a + b
}(10, 20)  // 30
```

### Closure (Access Outer Scope)
```go
counter := 0

increment := func() {
    counter++
}

increment()
increment()
fmt.Println(counter)  // 2
```

## Defer Statement

Execute function just before current function returns:

```go
func cleanup() {
    fmt.Println("Cleanup")
}

func main() {
    defer cleanup()
    
    fmt.Println("Doing work")
    // Output:
    // Doing work
    // Cleanup
}
```

### Multiple Defer (LIFO Order)
```go
for i := 1; i <= 3; i++ {
    defer fmt.Println(i)
}
// Output: 3 2 1
```

## Function Passing

### Function as Parameter
```go
func applyOperation(a, b int, operation func(int, int) int) int {
    return operation(a, b)
}

add := func(a, b int) int { return a + b }
result := applyOperation(5, 3, add)  // 8
```

### Returning Function
```go
func makeMultiplier(factor int) func(int) int {
    return func(x int) int {
        return x * factor
    }
}

triple := makeMultiplier(3)
fmt.Println(triple(5))  // 15
```

## Method vs Function

Methods are functions associated with types:

```go
type Circle struct {
    Radius float64
}

// Method - func (receiver) name() {..}
func (c Circle) Area() float64 {
    return 3.14159 * c.Radius * c.Radius
}

circle := Circle{Radius: 5}
fmt.Println(circle.Area())  // 78.53975
```

## Best Practices

✅ Keep functions focused on one task  
✅ Use meaningful function names  
✅ Validate input parameters  
✅ Handle errors explicitly  
✅ Avoid global state  
✅ Use variadic functions for flexibility  
✅ Document complex functions with comments  

## 📝 Exercises

1. Write a function to calculate factorial
2. Create a function that checks if a string is a palindrome
3. Write a function that filters even numbers from a slice
4. Create a function that merges two sorted slices
5. Write a variadic function for finding maximum value
6. Create a closure that counts invocations

Next: [Packages & Imports](../06-packages-imports/README.md)
