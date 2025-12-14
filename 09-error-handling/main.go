package main

import (
	"errors"
	"fmt"
	"strconv"
)

// ===== CUSTOM ERROR TYPE =====
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error in '%s': %s", e.Field, e.Message)
}

// ===== MAIN =====
func main() {
	// ===== BASIC ERROR HANDLING =====
	fmt.Println("=== BASIC ERROR HANDLING ===")

	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	result, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	}

	// ===== ERRORS.NEW() =====
	fmt.Println("\n=== ERRORS.NEW() ===")

	err = validateEmail("user@example.com")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Email is valid")
	}

	err = validateEmail("")
	if err != nil {
		fmt.Println("Error:", err)
	}

	// ===== FMT.ERRORF() =====
	fmt.Println("\n=== FMT.ERRORF() ===")

	age, err := parseAge("25")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Age:", age)
	}

	age, err = parseAge("invalid")
	if err != nil {
		fmt.Println("Error:", err)
	}

	// ===== CUSTOM ERROR TYPES =====
	fmt.Println("\n=== CUSTOM ERROR TYPES ===")

	err = validateUser("John", 25)
	if err != nil {
		fmt.Println("Error:", err)
	}

	err = validateUser("", 30)
	if err != nil {
		if ve, ok := err.(ValidationError); ok {
			fmt.Printf("Field: %s, Message: %s\n", ve.Field, ve.Message)
		}
	}

	err = validateUser("Jane", -5)
	if err != nil {
		if ve, ok := err.(ValidationError); ok {
			fmt.Printf("Field: %s, Message: %s\n", ve.Field, ve.Message)
		}
	}

	// ===== ERROR WRAPPING =====
	fmt.Println("\n=== ERROR WRAPPING ===")

	err = readUserData("user123")
	if err != nil {
		fmt.Println("Wrapped error:", err)
		// Check if original is specific error
		if errors.Is(err, errors.New("user not found")) {
			fmt.Println("User not found!")
		}
	}

	// ===== SENTINEL ERRORS =====
	fmt.Println("\n=== SENTINEL ERRORS ===")

	userName, err := findUser("alice")
	if err == ErrNotFound {
		fmt.Println("User not found")
	} else if err == nil {
		fmt.Println("User found:", userName)
	}

	userName, err = findUser("bob")
	if err == ErrNotFound {
		fmt.Println("User not found")
	}

	// ===== ERROR HANDLING IN LOOPS =====
	fmt.Println("\n=== ERROR HANDLING IN LOOPS ===")

	numbers := []string{"10", "20", "thirty", "40"}

	for i, numStr := range numbers {
		num, err := strconv.Atoi(numStr)
		if err != nil {
			fmt.Printf("Item[%d]: Error converting %q: %v\n", i, numStr, err)
			continue
		}
		fmt.Printf("Item[%d]: %d\n", i, num)
	}

	// ===== DEFER FOR CLEANUP =====
	fmt.Println("\n=== DEFER FOR CLEANUP ===")

	processWithCleanup()

	// ===== MULTIPLE ERROR RETURNS =====
	fmt.Println("\n=== MULTIPLE ERROR RETURNS ===")

	value, err := safeParse("42")
	if err != nil {
		fmt.Println("Parse error:", err)
	} else {
		fmt.Println("Parsed value:", value)
	}

	value, err = safeParse("invalid")
	if err != nil {
		fmt.Println("Parse error:", err)
	}
}

// ===== FUNCTION DEFINITIONS =====

// Divide with error handling
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Validate email using errors.New()
func validateEmail(email string) error {
	if len(email) == 0 {
		return errors.New("email cannot be empty")
	}
	if len(email) < 5 {
		return errors.New("email too short")
	}
	return nil
}

// Parse age using fmt.Errorf()
func parseAge(ageStr string) (int, error) {
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		return 0, fmt.Errorf("invalid age format: %q: %w", ageStr, err)
	}
	if age < 0 || age > 150 {
		return 0, fmt.Errorf("age out of valid range: %d", age)
	}
	return age, nil
}

// Validate user with custom error type
func validateUser(name string, age int) error {
	if len(name) == 0 {
		return ValidationError{Field: "name", Message: "cannot be empty"}
	}
	if age < 0 {
		return ValidationError{Field: "age", Message: "cannot be negative"}
	}
	if age > 150 {
		return ValidationError{Field: "age", Message: "unrealistic age"}
	}
	return nil
}

// Read user data with error wrapping
func readUserData(userID string) error {
	if userID != "user123" {
		return fmt.Errorf("failed to read user data: %w", errors.New("user not found"))
	}
	return nil
}

// Sentinel errors
var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid")
)

// Find user with sentinel error
func findUser(username string) (string, error) {
	users := map[string]string{
		"alice": "Alice Smith",
		"bob":   "Bob Johnson",
	}

	if name, exists := users[username]; exists {
		return name, nil
	}
	return "", ErrNotFound
}

// Process with cleanup using defer
func processWithCleanup() {
	fmt.Println("Starting process...")
	defer func() {
		fmt.Println("Cleanup: Resources released")
	}()

	fmt.Println("Processing data...")
	// Simulate some work
}

// Safe parse with proper error handling
func safeParse(input string) (int, error) {
	if len(input) == 0 {
		return 0, fmt.Errorf("input cannot be empty")
	}

	value, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %q as integer: %w", input, err)
	}

	return value, nil
}
