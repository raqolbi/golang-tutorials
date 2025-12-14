package main

import "fmt"

func isNumberPrime(n int) bool {
	// Check if a number is prime
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func sumNumbers(nums []int) int {
	// Sum all numbers in slice
	sum := 0
	for _, num := range nums {
		sum += num
	}
	return sum
}

func reverseString(s string) string {
	// Reverse a string
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func main() {
	// ===== IF STATEMENT =====
	fmt.Println("=== IF STATEMENT ===")
	age := 18
	if age >= 18 {
		fmt.Println("You are an adult")
	}

	// ===== IF-ELSE =====
	fmt.Println("\n=== IF-ELSE ===")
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

	// ===== IF WITH SHORT STATEMENT =====
	fmt.Println("\n=== IF WITH SHORT STATEMENT ===")
	if x := 10; x > 5 {
		fmt.Printf("x (%d) is greater than 5\n", x)
	}

	// ===== COMPARISON & LOGICAL OPERATORS =====
	fmt.Println("\n=== COMPARISON & LOGICAL OPERATORS ===")
	x := 10
	y := 20
	fmt.Printf("x=%d, y=%d\n", x, y)
	fmt.Printf("x == y: %v\n", x == y)
	fmt.Printf("x != y: %v\n", x != y)
	fmt.Printf("x < y: %v\n", x < y)
	fmt.Printf("x > y: %v\n", x > y)

	// Logical operators
	name := "John"
	hasLicense := true
	fmt.Println("\nLogical Operators:")
	fmt.Printf("name=\"%s\", hasLicense=%v\n", name, hasLicense)
	fmt.Printf("len(name) > 0 && hasLicense: %v\n", len(name) > 0 && hasLicense)
	fmt.Printf("len(name) == 0 || !hasLicense: %v\n", len(name) == 0 || !hasLicense)

	// ===== SWITCH STATEMENT =====
	fmt.Println("\n=== SWITCH STATEMENT ===")
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	default:
		fmt.Println("Weekend")
	}

	// ===== SWITCH WITH MULTIPLE CASES =====
	fmt.Println("\n=== SWITCH WITH MULTIPLE CASES ===")
	char := 'a'
	switch char {
	case 'a', 'e', 'i', 'o', 'u':
		fmt.Printf("'%c' is a vowel\n", char)
	case 'b', 'c', 'd', 'f':
		fmt.Printf("'%c' is a consonant\n", char)
	default:
		fmt.Printf("'%c' is not a letter\n", char)
	}

	// ===== SWITCH WITH EXPRESSION =====
	fmt.Println("\n=== SWITCH WITH EXPRESSION ===")
	temp := 25
	switch {
	case temp < 0:
		fmt.Println("Freezing")
	case temp < 15:
		fmt.Println("Cold")
	case temp < 25:
		fmt.Println("Cool")
	case temp < 35:
		fmt.Println("Warm")
	default:
		fmt.Println("Hot")
	}

	// ===== FOR LOOP (TRADITIONAL) =====
	fmt.Println("\n=== FOR LOOP (TRADITIONAL) ===")
	fmt.Println("Count from 0 to 4:")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// ===== FOR LOOP (RANGE - SLICE) =====
	fmt.Println("\n=== FOR LOOP (RANGE - SLICE) ===")
	fruits := []string{"apple", "banana", "orange", "mango"}
	fmt.Println("With index and value:")
	for i, fruit := range fruits {
		fmt.Printf("  [%d] = %s\n", i, fruit)
	}
	fmt.Println("With value only:")
	for _, fruit := range fruits {
		fmt.Printf("  - %s\n", fruit)
	}

	// ===== FOR LOOP (RANGE - MAP) =====
	fmt.Println("\n=== FOR LOOP (RANGE - MAP) ===")
	scores := map[string]int{
		"Alice":   90,
		"Bob":     85,
		"Charlie": 95,
	}
	for name, score := range scores {
		fmt.Printf("%s: %d\n", name, score)
	}

	// ===== FOR LOOP (WHILE-LIKE) =====
	fmt.Println("\n=== FOR LOOP (WHILE-LIKE) ===")
	count := 0
	for count < 5 {
		fmt.Printf("%d ", count)
		count++
	}
	fmt.Println()

	// ===== BREAK AND CONTINUE =====
	fmt.Println("\n=== BREAK AND CONTINUE ===")
	fmt.Println("Print odd numbers < 8:")
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue  // Skip even numbers
		}
		if i > 7 {
			break     // Stop at 8
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// ===== NESTED LOOPS =====
	fmt.Println("\n=== NESTED LOOPS ===")
	fmt.Println("Times table (1-3):")
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fmt.Printf("%d ", i*j)
		}
	}
	fmt.Println()

	// ===== INFINITE LOOP WITH BREAK =====
	fmt.Println("\n=== INFINITE LOOP WITH BREAK ===")
	i := 0
	for {
		if i >= 3 {
			break
		}
		fmt.Printf("%d ", i)
		i++
	}
	fmt.Println()

	// ===== FOR LOOP (RANGE - STRING) =====
	fmt.Println("\n=== FOR LOOP (RANGE - STRING) ===")
	text := "hello"
	fmt.Printf("Characters in \"%s\":\n", text)
	for i, char := range text {
		fmt.Printf("  [%d] = %c\n", i, char)
	}

	// ===== HELPER FUNCTIONS =====
	fmt.Println("\n=== HELPER FUNCTIONS ===")
	// Check if number is prime
	isPrime := isNumberPrime(17)
	fmt.Printf("Is 17 prime? %v\n", isPrime)
	isPrime = isNumberPrime(4)
	fmt.Printf("Is 4 prime? %v\n", isPrime)

	// Sum of numbers
	nums := []int{1, 2, 3, 4, 5}
	sum := sumNumbers(nums)
	fmt.Printf("Sum of %v: %d\n", nums, sum)

	// Reverse string
	original := "golang"
	reversed := reverseString(original)
	fmt.Printf("Reverse of \"%s\": \"%s\"\n", original, reversed)
}



























































































































































































































































