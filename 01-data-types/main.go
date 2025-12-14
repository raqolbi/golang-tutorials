package main

import (
	"fmt"
	"strconv"
)

func main() {
	// ===== INTEGER TYPES =====
	fmt.Println("=== INTEGER TYPES ===")
	var age int = 25
	var count uint = 100
	var bigNumber int64 = 9223372036854775807

	fmt.Printf("age: %d (type: %T)\n", age, age)
	fmt.Printf("count: %d (type: %T)\n", count, count)
	fmt.Printf("bigNumber: %d (type: %T)\n", bigNumber, bigNumber)

	// ===== FLOATING POINT TYPES =====
	fmt.Println("\n=== FLOATING POINT TYPES ===")
	var price float64 = 19.99
	var temperature float32 = 98.6

fmt.Printf("price: %f (type: %T)\n", price, price)

// ===== MULTIPLE DECLARATIONS =====
fmt.Println("\n=== MULTIPLE DECLARATIONS ===")
var (
	year    int    = 2024
	city    string = "New York"
	country string = "USA"
)
fmt.Printf("year: %d\n", year)
fmt.Printf("city: %s\n", city)
fmt.Printf("country: %s\n", country)

// ===== ZERO VALUES =====
fmt.Println("\n=== ZERO VALUES ===")
var zeroFloat float64
var zeroBool bool
var zeroStr string
var zeroInt int
fmt.Printf("zero float: %f\n", zeroFloat)
fmt.Printf("zero bool: %v\n", zeroBool)
fmt.Printf("zero string: \"%s\"\n", zeroStr)
fmt.Printf("zero int: %d\n", zeroInt)

// ===== CONSTANTS =====
fmt.Println("\n=== CONSTANTS ===")
const MaxRetries = 5
const Greeting = "Welcome to Golang"
const Pi = 3.14159
fmt.Printf("MaxRetries: %d\n", MaxRetries)
fmt.Printf("Greeting: %s\n", Greeting)
fmt.Printf("Pi: %f\n", Pi)

// ===== STRING CONVERSION =====
fmt.Println("\n=== STRING CONVERSION ===")
str := "123"
num, _ := strconv.Atoi(str)
fmt.Printf("String to int: %s -> %d\n", str, num)
s := strconv.Itoa(789)
fmt.Printf("Int to string: %d -> %s\n", 789, s)
numFloat64, _ := strconv.ParseFloat("3.14", 64)
fmt.Printf("String to float64: \"3.14\" -> %f\n", numFloat64)

// ===== TYPE CONVERSION =====
fmt.Println("\n=== TYPE CONVERSION ===")
var intValue int = 42
var floatValue float64 = float64(intValue)
fmt.Printf("int to float64: %d -> %f\n", intValue, floatValue)
var floatNum float64 = 3.14
var intNum int = int(floatNum)
fmt.Printf("float64 to int: %f -> %d (loses decimal)\n", floatNum, intNum)

// ===== SHORT DECLARATION =====
fmt.Println("\n=== SHORT DECLARATION ===")
firstName := "Alice"
lastName := "Smith"
yearsExperience := 5
fmt.Printf("firstName: %s\n", firstName)
fmt.Printf("lastName: %s\n", lastName)
fmt.Printf("yearsExperience: %d\n", yearsExperience)

// ===== BYTE & RUNE =====
fmt.Println("\n=== BYTE & RUNE ===")
var char byte = 'A'
var emoji rune = '😀'
fmt.Printf("char: %c (type: %T)\n", char, char)
fmt.Printf("emoji: %c (type: %T)\n", emoji, emoji)

// ===== BOOLEAN TYPE =====
fmt.Println("\n=== BOOLEAN TYPE ===")
var isActive bool = true
var completed bool = false
fmt.Printf("isActive: %v (type: %T)\n", isActive, isActive)
fmt.Printf("completed: %v (type: %T)\n", completed, completed)

// ===== STRING TYPE =====
fmt.Println("\n=== STRING TYPE ===")
var name string = "John Doe"
message := "Hello, Golang!"
fmt.Printf("name: %s (type: %T)\n", name, name)
fmt.Printf("message: %s (type: %T)\n", message, message)
fmt.Printf("temperature: %f (type: %T)\n", temperature, temperature)


























































































}	