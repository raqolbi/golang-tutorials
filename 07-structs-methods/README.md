# Tutorial 7: Structs & Methods

## Overview
Structs are composite data types that group related data together. Methods are functions associated with structs.

## Struct Declaration

### Basic Struct
```go
type Person struct {
    Name string
    Age  int
    Email string
}
```

### Struct Initialization
```go
// Method 1: Named fields
person := Person{
    Name:  "John",
    Age:   30,
    Email: "john@example.com",
}

// Method 2: Positional (order matters!)
person := Person{"Jane", 25, "jane@example.com"}

// Method 3: Partial initialization (other fields get zero values)
person := Person{Name: "Bob"}  // Age: 0, Email: ""

// Method 4: Empty struct
person := Person{}
```

### Accessing Struct Fields
```go
fmt.Println(person.Name)
fmt.Println(person.Age)

person.Age = 31  // Modify field
```

## Structs with Tags

Tags provide metadata about struct fields:

```go
type User struct {
    Name  string `json:"name" db:"user_name"`
    Email string `json:"email" db:"email_address"`
    Age   int    `json:"age" db:"age"`
}
```

Common tags:
- `json` - JSON marshaling
- `db` - Database column mapping
- `xml` - XML marshaling
- `validate` - Validation rules

## Nested Structs

```go
type Address struct {
    Street string
    City   string
    State  string
    Zip    string
}

type Employee struct {
    Name    string
    Age     int
    Address Address
}

emp := Employee{
    Name: "John",
    Age:  30,
    Address: Address{
        Street: "123 Main St",
        City:   "New York",
    },
}

fmt.Println(emp.Address.City)  // New York
```

## Embedded Structs (Composition)

```go
type Person struct {
    Name string
    Age  int
}

type Employee struct {
    Person  // Embedded struct
    Salary  int
    Title   string
}

emp := Employee{
    Person: Person{Name: "Alice", Age: 30},
    Salary: 50000,
    Title:  "Developer",
}

fmt.Println(emp.Name)      // Promoted field
fmt.Println(emp.Person.Name)  // Full access
```

## Methods

Methods are functions with a receiver:

```go
type Circle struct {
    Radius float64
}

// Method with value receiver
func (c Circle) Area() float64 {
    return 3.14159 * c.Radius * c.Radius
}

// Method with pointer receiver
func (c *Circle) Scale(factor float64) {
    c.Radius *= factor
}

circle := Circle{Radius: 5}
fmt.Println(circle.Area())      // 78.53975

circle.Scale(2)  // Doubles radius
fmt.Println(circle.Radius)      // 10
```

## Value Receiver vs Pointer Receiver

### Value Receiver (Copy)
```go
type Count struct {
    Value int
}

func (c Count) Increment() {
    c.Value++  // Changes only the copy
}

count := Count{Value: 5}
count.Increment()
fmt.Println(count.Value)  // Still 5
```

### Pointer Receiver (Reference)
```go
func (c *Count) Increment() {
    c.Value++  // Changes the original
}

count := Count{Value: 5}
count.Increment()
fmt.Println(count.Value)  // 6
```

## String Representation

```go
type Person struct {
    Name string
    Age  int
}

// Implement String() method
func (p Person) String() string {
    return fmt.Sprintf("%s (%d years old)", p.Name, p.Age)
}

person := Person{Name: "John", Age: 30}
fmt.Println(person)  // John (30 years old)
```

## Struct Comparison

```go
type Point struct {
    X int
    Y int
}

p1 := Point{1, 2}
p2 := Point{1, 2}
p3 := Point{2, 3}

fmt.Println(p1 == p2)  // true
fmt.Println(p1 == p3)  // false
```

## Anonymous Structs

```go
person := struct {
    Name string
    Age  int
}{
    Name: "John",
    Age:  30,
}

fmt.Println(person.Name)
```

## Pointers to Structs

```go
type User struct {
    Name  string
    Email string
}

user := User{Name: "Alice", Email: "alice@example.com"}
userPtr := &user

// Both work (automatic dereferencing)
fmt.Println(userPtr.Name)
fmt.Println((*userPtr).Name)

// Modify through pointer
userPtr.Email = "newemail@example.com"
```

## Best Practices

✅ Use pointer receivers when modifying struct  
✅ Use value receivers for small, immutable operations  
✅ Group related fields together  
✅ Use meaningful field names  
✅ Document public struct fields  
✅ Prefer composition over inheritance  

## 📝 Exercises

1. Create a `Book` struct with title, author, ISBN, pages
2. Create a `Rectangle` struct with methods for Area and Perimeter
3. Create a `BankAccount` struct with Deposit and Withdraw methods
4. Embed a struct within another struct
5. Implement String() method for custom formatting

Next: [Interfaces](../08-interfaces/README.md)
