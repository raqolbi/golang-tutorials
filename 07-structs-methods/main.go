package main

import "fmt"

// ===== TYPE DEFINITIONS AT PACKAGE LEVEL =====

type Person struct {
	Name  string
	Age   int
	Email string
}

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

type Base struct {
	ID   int
	Name string
}

type Extended struct {
	Base  // Embedded struct
	Value float64
}

type Circle struct {
	Radius float64
}

type BankAccount struct {
	Owner   string
	Balance float64
}

type Counter struct {
	Value int
}

type Rectangle struct {
	Width  float64
	Height float64
}

type Point struct {
	X int
	Y int
}

// ===== CIRCLE METHODS =====
func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Circumference() float64 {
	return 2 * 3.14159 * c.Radius
}

// ===== BANKACCOUNT METHODS =====
func (b *BankAccount) Deposit(amount float64) {
	if amount > 0 {
		b.Balance += amount
	}
}

func (b *BankAccount) Withdraw(amount float64) {
	if amount > 0 && amount <= b.Balance {
		b.Balance -= amount
	}
}

// ===== COUNTER METHODS =====
func (c Counter) IncrementValue() {
	c.Value++  // Only modifies copy
}

func (c *Counter) IncrementPointer() {
	c.Value++  // Modifies original
}

// ===== RECTANGLE METHODS =====
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) String() string {
	return fmt.Sprintf("Rectangle{Width: %.2f, Height: %.2f}", r.Width, r.Height)
}

// ===== MAIN FUNCTION =====
func main() {
	// ===== STRUCT DECLARATION =====
	fmt.Println("=== STRUCT DECLARATION ===")

	person := Person{
		Name:  "John Doe",
		Age:   30,
		Email: "john@example.com",
	}

	fmt.Printf("Name: %s\n", person.Name)
	fmt.Printf("Age: %d\n", person.Age)
	fmt.Printf("Email: %s\n", person.Email)

	// ===== STRUCT INITIALIZATION METHODS =====
	fmt.Println("\n=== STRUCT INITIALIZATION METHODS ===")

	// Positional initialization
	person2 := Person{"Jane Smith", 25, "jane@example.com"}
	fmt.Println("Positional init:", person2.Name)

	// Partial initialization
	person3 := Person{Name: "Bob", Age: 35}
	fmt.Printf("Partial init: Name=%s, Age=%d, Email=\"%s\"\n", person3.Name, person3.Age, person3.Email)

	// Empty struct (zero values)
	person4 := Person{}
	fmt.Printf("Empty struct: Name=\"%s\", Age=%d\n", person4.Name, person4.Age)

	// ===== MODIFYING STRUCT FIELDS =====
	fmt.Println("\n=== MODIFYING STRUCT FIELDS ===")

	person.Age = 31
	person.Email = "newemail@example.com"
	fmt.Printf("Modified: Name=%s, Age=%d, Email=%s\n", person.Name, person.Age, person.Email)

	// ===== NESTED STRUCTS =====
	fmt.Println("\n=== NESTED STRUCTS ===")

	emp := Employee{
		Name: "Alice Johnson",
		Age:  28,
		Address: Address{
			Street: "123 Main Street",
			City:   "New York",
			State:  "NY",
			Zip:    "10001",
		},
	}

	fmt.Printf("Employee: %s\n", emp.Name)
	fmt.Printf("Address: %s, %s, %s %s\n", emp.Address.Street, emp.Address.City, emp.Address.State, emp.Address.Zip)

	// ===== EMBEDDED STRUCTS =====
	fmt.Println("\n=== EMBEDDED STRUCTS ===")

	ext := Extended{
		Base:  Base{ID: 1, Name: "Item"},
		Value: 99.99,
	}

	fmt.Printf("ID: %d\n", ext.ID)           // Promoted field
	fmt.Printf("Name: %s\n", ext.Name)       // Promoted field
	fmt.Printf("Value: %.2f\n", ext.Value)
	fmt.Printf("Full Base: %+v\n", ext.Base)

	// ===== METHODS WITH VALUE RECEIVER =====
	fmt.Println("\n=== METHODS WITH VALUE RECEIVER ===")

	circle := Circle{Radius: 5}
	fmt.Printf("Radius: %.2f\n", circle.Radius)
	fmt.Printf("Area: %.2f\n", circle.Area())
	fmt.Printf("Circumference: %.2f\n", circle.Circumference())

	// ===== METHODS WITH POINTER RECEIVER =====
	fmt.Println("\n=== METHODS WITH POINTER RECEIVER ===")

	account := BankAccount{Owner: "John", Balance: 1000}
	fmt.Printf("Initial balance: $%.2f\n", account.Balance)

	account.Deposit(500)
	fmt.Printf("After deposit: $%.2f\n", account.Balance)

	account.Withdraw(200)
	fmt.Printf("After withdrawal: $%.2f\n", account.Balance)

	// ===== RECEIVER BEHAVIOR =====
	fmt.Println("\n=== RECEIVER BEHAVIOR ===")

	counter := Counter{Value: 0}

	// Value receiver doesn't modify
	counter.IncrementValue()
	fmt.Printf("After IncrementValue (value receiver): %d\n", counter.Value)

	// Pointer receiver modifies
	counter.IncrementPointer()
	fmt.Printf("After IncrementPointer (pointer receiver): %d\n", counter.Value)

	// ===== STRING REPRESENTATION =====
	fmt.Println("\n=== STRING REPRESENTATION ===")

	rect := Rectangle{Width: 5, Height: 3}
	fmt.Printf("Rectangle: %s\n", rect.String())
	fmt.Printf("Area: %.2f\n", rect.Area())

	// ===== STRUCT COMPARISON =====
	fmt.Println("\n=== STRUCT COMPARISON ===")

	p1 := Point{1, 2}
	p2 := Point{1, 2}
	p3 := Point{2, 3}

	fmt.Printf("p1 (%+v) == p2 (%+v): %v\n", p1, p2, p1 == p2)
	fmt.Printf("p1 (%+v) == p3 (%+v): %v\n", p1, p3, p1 == p3)

	// ===== ANONYMOUS STRUCT =====
	fmt.Println("\n=== ANONYMOUS STRUCT ===")

	person5 := struct {
		Name string
		Age  int
		City string
	}{
		Name: "Charlie",
		Age:  40,
		City: "Boston",
	}

	fmt.Printf("Anonymous struct: %s, %d, %s\n", person5.Name, person5.Age, person5.City)

	// ===== POINTERS TO STRUCTS =====
	fmt.Println("\n=== POINTERS TO STRUCTS ===")

	original := Person{Name: "David", Age: 50, Email: "david@example.com"}
	ptr := &original

	fmt.Printf("Through pointer: %s\n", ptr.Name)
	fmt.Printf("Through pointer (explicit): %s\n", (*ptr).Name)

	ptr.Age = 51
	fmt.Printf("Modified through pointer: %d\n", original.Age)
}

