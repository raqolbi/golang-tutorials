package calculator

// Add returns the sum of two numbers
func Add(a, b int) int {
	return a + b
}

// Subtract returns the difference of two numbers
func Subtract(a, b int) int {
	return a - b
}

// Multiply returns the product of two numbers
func Multiply(a, b int) int {
	return a * b
}

// Divide returns the quotient of two numbers (integer division)
func Divide(a, b int) int {
	if b == 0 {
		return 0  // Handle division by zero
	}
	return a / b
}

// Modulo returns the remainder of a divided by b
func Modulo(a, b int) int {
	if b == 0 {
		return 0
	}
	return a % b
}

// Power returns a raised to power b
func Power(a, b int) int {
	if b == 0 {
		return 1
	}
	result := 1
	for i := 0; i < b; i++ {
		result *= a
	}
	return result
}
