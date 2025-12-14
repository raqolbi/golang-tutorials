package main

import (
	"fmt"
	"math"
	"strings"
	"time"
	"strconv"
)

func main() {
	// ===== FMT PACKAGE =====
	fmt.Println("=== FMT PACKAGE ===")

	fmt.Println("Simple print:")
	fmt.Println("Hello, Golang!")

	fmt.Println("\nFormatted print:")
	fmt.Printf("Name: %s, Age: %d, Height: %.2f\n", "John", 25, 180.5)

	formatted := fmt.Sprintf("Value: %d", 42)
	fmt.Println(formatted)

	// ===== STRINGS PACKAGE =====
	fmt.Println("\n=== STRINGS PACKAGE ===")

	text := "Hello, Golang!"

	fmt.Printf("Original: %s\n", text)
	fmt.Printf("ToUpper: %s\n", strings.ToUpper(text))
	fmt.Printf("ToLower: %s\n", strings.ToLower(text))

	fmt.Printf("\nContains 'Golang': %v\n", strings.Contains(text, "Golang"))
	fmt.Printf("Contains 'Go': %v\n", strings.Contains(text, "Go"))

	csv := "apple,banana,orange,mango"
	fruits := strings.Split(csv, ",")
	fmt.Printf("Split \"%s\": %v\n", csv, fruits)

	joined := strings.Join([]string{"a", "b", "c"}, "-")
	fmt.Printf("Joined: %s\n", joined)

	trimmed := strings.TrimSpace("  hello world  ")
	fmt.Printf("Trimmed: \"%s\"\n", trimmed)

	hasPrefix := strings.HasPrefix("golang.org", "golang")
	hasSuffix := strings.HasSuffix("golang.org", ".org")
	fmt.Printf("Prefix check: %v, Suffix check: %v\n", hasPrefix, hasSuffix)

	// ===== MATH PACKAGE =====
	fmt.Println("\n=== MATH PACKAGE ===")

	fmt.Printf("Abs(-5.5): %.2f\n", math.Abs(-5.5))
	fmt.Printf("Ceil(4.3): %.0f\n", math.Ceil(4.3))
	fmt.Printf("Floor(4.7): %.0f\n", math.Floor(4.7))
	fmt.Printf("Round(4.5): %.0f\n", math.Round(4.5))
	fmt.Printf("Max(5, 3): %.0f\n", math.Max(5, 3))
	fmt.Printf("Min(5, 3): %.0f\n", math.Min(5, 3))
	fmt.Printf("Sqrt(16): %.0f\n", math.Sqrt(16))
	fmt.Printf("Sqrt(2): %.4f\n", math.Sqrt(2))
	fmt.Printf("Pow(2, 3): %.0f\n", math.Pow(2, 3))
	fmt.Printf("Pow(2, 10): %.0f\n", math.Pow(2, 10))

	// ===== TIME PACKAGE =====
	fmt.Println("\n=== TIME PACKAGE ===")

	now := time.Now()
	fmt.Printf("Current time: %v\n", now)
	fmt.Printf("Year: %d, Month: %v, Day: %d\n", now.Year(), now.Month(), now.Day())
	fmt.Printf("Hour: %d, Minute: %d, Second: %d\n", now.Hour(), now.Minute(), now.Second())

	// Create specific date
	specificTime := time.Date(2024, 12, 25, 10, 30, 0, 0, time.UTC)
	fmt.Printf("Specific date: %v\n", specificTime)

	// Duration and formatting
	duration := 2 * time.Hour
	fmt.Printf("Duration: %v\n", duration)

	// Format time
	fmt.Printf("Formatted: %s\n", now.Format("2006-01-02 15:04:05"))

	// ===== STRCONV PACKAGE =====
	fmt.Println("\n=== STRCONV PACKAGE ===")

	// String to int
	numStr := "123"
	num, err := strconv.Atoi(numStr)
	if err == nil {
		fmt.Printf("String to int: \"%s\" -> %d\n", numStr, num)
	}

	// Int to string
	intVal := 456
	strVal := strconv.Itoa(intVal)
	fmt.Printf("Int to string: %d -> \"%s\"\n", intVal, strVal)

	// String to float
	floatStr := "3.14159"
	floatVal, _ := strconv.ParseFloat(floatStr, 64)
	fmt.Printf("String to float: \"%s\" -> %.5f\n", floatStr, floatVal)

	// String to bool
	boolStr := "true"
	boolVal, _ := strconv.ParseBool(boolStr)
	fmt.Printf("String to bool: \"%s\" -> %v\n", boolStr, boolVal)

	// Float to string
	formatFloat := strconv.FormatFloat(3.14159, 'f', 2, 64)
	fmt.Printf("Float to string: %.5f -> \"%s\"\n", 3.14159, formatFloat)

	// ===== USING CUSTOM PACKAGE (simulation) =====
	fmt.Println("\n=== CUSTOM PACKAGE SIMULATION ===")
	fmt.Println("See folders 06-packages-imports/calculator for custom package example")
}
