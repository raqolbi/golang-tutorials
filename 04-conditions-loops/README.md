# Tutorial 4: Conditions & Loops

## Overview
Control flow statements allow you to execute different code based on conditions and repeat code blocks. This is fundamental to programming logic.

## Conditional Statements

### If Statement
```go
age := 18

if age >= 18 {
    fmt.Println("You are an adult")
}
```

### If-Else
```go
score := 75

if score >= 80 {
    fmt.Println("Grade: A")
} else if score >= 70 {
    fmt.Println("Grade: B")
} else if score >= 60 {
    fmt.Println("Grade: C")
} else {
    fmt.Println("Grade: F")
}
```

### If with Short Statement
```go
// Initialize variable inside if
if count := getCount(); count > 10 {
    fmt.Println("Count is greater than 10")
}
// count is not accessible here
```

### Comparison Operators
```go
x := 10
y := 20

x == y  // false
x != y  // true
x < y   // true
x <= y  // true
x > y   // false
x >= y  // false
```

### Logical Operators
```go
age := 25
hasLicense := true

// AND operator
if age >= 18 && hasLicense {
    fmt.Println("Can drive")
}

// OR operator
if age < 18 || !hasLicense {
    fmt.Println("Cannot drive")
}

// NOT operator
if !hasLicense {
    fmt.Println("Need a license")
}
```

## Switch Statement

### Basic Switch
```go
day := 3

switch day {
case 1:
    fmt.Println("Monday")
case 2:
    fmt.Println("Tuesday")
case 3:
    fmt.Println("Wednesday")
default:
    fmt.Println("Other day")
}
```

### Switch with Multiple Cases
```go
char := 'b'

switch char {
case 'a', 'e', 'i', 'o', 'u':
    fmt.Println("Vowel")
case 'b', 'c', 'd':
    fmt.Println("Consonant")
default:
    fmt.Println("Not a letter")
}
```

### Switch with Expression
```go
score := 85

switch {
case score >= 90:
    fmt.Println("Grade: A")
case score >= 80:
    fmt.Println("Grade: B")
case score >= 70:
    fmt.Println("Grade: C")
default:
    fmt.Println("Grade: F")
}
```

## Loops

### For Loop (Traditional)
```go
for i := 0; i < 5; i++ {
    fmt.Println(i)  // 0 1 2 3 4
}
```

### For Loop (Range)
```go
// Over slice
fruits := []string{"apple", "banana", "orange"}
for i, fruit := range fruits {
    fmt.Printf("%d: %s\n", i, fruit)
}

// Over map
scores := map[string]int{"Alice": 90, "Bob": 85}
for name, score := range scores {
    fmt.Printf("%s: %d\n", name, score)
}

// Over string (returns runes)
for i, char := range "hello" {
    fmt.Printf("%d: %c\n", i, char)
}
```

### For Loop (While-like)
```go
count := 0
for count < 5 {
    fmt.Println(count)
    count++
}
```

### Infinite Loop with Break
```go
i := 0
for {
    if i >= 5 {
        break
    }
    fmt.Println(i)
    i++
}
```

### Continue and Break
```go
for i := 0; i < 10; i++ {
    if i%2 == 0 {
        continue  // Skip even numbers
    }
    if i > 7 {
        break     // Stop at 8
    }
    fmt.Println(i)  // 1 3 5 7
}
```

### Nested Loops
```go
for i := 1; i <= 3; i++ {
    for j := 1; j <= 3; j++ {
        fmt.Printf("%d ", i*j)
    }
    fmt.Println()
}
// Output: 1 2 3
//         2 4 6
//         3 6 9
```

## Common Patterns

### Range with Index Only
```go
for i := range array {
    // Use i, ignore value
}
```

### Range with Value Only
```go
for _, value := range array {
    // Use value, ignore index
}
```

### Validation Pattern
```go
if value < 0 || value > 100 {
    return fmt.Errorf("value must be between 0 and 100")
}
```

### Guard Clause Pattern
```go
if len(name) == 0 {
    return "name cannot be empty"
}
// Continue with valid name...
```

## Summary Table

| Keyword | Purpose |
|---------|---------|
| `if` | Execute if condition true |
| `else` | Execute if condition false |
| `switch` | Multiple conditions |
| `case` | Switch branch |
| `default` | Switch fallback |
| `for` | Loop |
| `break` | Exit loop/switch |
| `continue` | Skip to next iteration |
| `&&` | Logical AND |
| `\|\|` | Logical OR |
| `!` | Logical NOT |

## 📝 Exercises

1. Write a program that checks if a number is even or odd
2. Create a grading system (A, B, C, D, F) based on score
3. Write a program that prints times table (1-10)
4. Find the sum of numbers in a slice using a loop
5. Write a program that reverses a string using a loop
6. Check if a number is prime
7. Find the maximum value in a slice using a loop

Next: [Functions](../05-functions/README.md)
