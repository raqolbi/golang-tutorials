package main

import "fmt"

func main() {
	// ===== BASIC FUNCTION =====
	fmt.Println("=== BASIC FUNCTION ===")
	greet()

	// ===== FUNCTION WITH PARAMETERS =====
	fmt.Println("\n=== FUNCTION WITH PARAMETERS ===")
	add(5, 3)
	add(10, 20)

	// ===== FUNCTION WITH RETURN VALUE =====
	fmt.Println("\n=== FUNCTION WITH RETURN VALUE ===")
	result := multiply(4, 5)
	fmt.Printf("4 * 5 = %d\n", result)

	// ===== MULTIPLE RETURN VALUES =====
	fmt.Println("\n=== MULTIPLE RETURN VALUES ===")
	quotient, remainder := divideWithRemainder(17, 5)
	fmt.Printf("17 / 5 = %d with remainder %d\n", quotient, remainder)

	// ===== MULTIPLE PARAMETERS (SAME TYPE) =====
	fmt.Println("\n=== MULTIPLE PARAMETERS (SAME TYPE) ===")
	sum := sumThree(10, 20, 30)
	fmt.Printf("Sum: %d\n", sum)

		// ===== VARIADIC FUNCTIONS =====
		fmt.Println("\n=== VARIADIC FUNCTIONS ===")
		total1 := sumVariadic(1, 2, 3)
		fmt.Printf("Sum of 1,2,3: %d\n", total1)
	
		total2 := sumVariadic(1, 2, 3, 4, 5)
		fmt.Printf("Sum of 1,2,3,4,5: %d\n", total2)
	
		// ===== NAMED RETURN VALUES =====
		fmt.Println("\n=== NAMED RETURN VALUES ===")
		area, perimeter := rectangleInfo(5, 3)
		fmt.Printf("Area: %d, Perimeter: %d\n", area, perimeter)
	
		// ===== FUNCTION WITH SLICE PARAMETER =====
		fmt.Println("\n=== FUNCTION WITH SLICE PARAMETER ===")
		numbers := []int{10, 20, 30, 40, 50}
		avg := average(numbers)
		fmt.Printf("Average of %v: %.2f\n", numbers, avg)
	
		// ===== ANONYMOUS FUNCTION =====
		fmt.Println("\n=== ANONYMOUS FUNCTION ===")
		multiply2 := func(a, b int) int {
			return a * b
		}
		fmt.Printf("5 * 6 = %d\n", multiply2(5, 6))
	
		result2 := func(a, b int) int {
			return a + b
		}(100, 200)
		fmt.Printf("100 + 200 = %d\n", result2)
	
		// ===== CLOSURE =====
		fmt.Println("\n=== CLOSURE ===")
		counter := 0
		increment := func() {
			counter++
		}
		fmt.Printf("Counter: %d\n", counter)
		increment()
		increment()
		increment()
		fmt.Printf("After 3 increments: %d\n", counter)
	
		// ===== DEFER STATEMENT =====
		fmt.Println("\n=== DEFER STATEMENT ===")
		deferExample()
	
		// ===== FUNCTION AS PARAMETER =====
		fmt.Println("\n=== FUNCTION AS PARAMETER ===")
		addFunc := func(a, b int) int { return a + b }
		subtractFunc := func(a, b int) int { return a - b }
		result3 := applyOperation(10, 5, addFunc)
		fmt.Printf("10 + 5 = %d\n", result3)
		result4 := applyOperation(10, 5, subtractFunc)
		fmt.Printf("10 - 5 = %d\n", result4)
	
		// ===== FUNCTION RETURNING FUNCTION =====
		fmt.Println("\n=== FUNCTION RETURNING FUNCTION ===")
		double := makeMultiplier(2)
		triple := makeMultiplier(3)
		fmt.Printf("double(5) = %d\n", double(5))
		fmt.Printf("triple(5) = %d\n", triple(5))
	
		// ===== HELPER FUNCTIONS =====
		fmt.Println("\n=== HELPER FUNCTIONS ===")
		fact := factorial(5)
		fmt.Printf("Factorial of 5: %d\n", fact)
	
		isPalin1 := isPalindrome("racecar")
		isPalin2 := isPalindrome("hello")
		fmt.Printf("Is 'racecar' palindrome? %v\n", isPalin1)
		fmt.Printf("Is 'hello' palindrome? %v\n", isPalin2)
	
		allNums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		evens := filterEven(allNums)
		fmt.Printf("Even numbers from %v: %v\n", allNums, evens)
	}
	
	func greet() {
		fmt.Println("Hello, Golang!")
	}
	
	func add(a int, b int) {
		result := a + b
		fmt.Printf("%d + %d = %d\n", a, b, result)
	}
	
	func multiply(a int, b int) int {
		return a * b
	}
	
	func divideWithRemainder(a int, b int) (int, int) {
		quotient := a / b
		remainder := a % b
		return quotient, remainder
	}
	
	func sumThree(a, b, c int) int {
		return a + b + c
	}
	
	func sumVariadic(numbers ...int) int {
		total := 0
		for _, num := range numbers {
			total += num
		}
		return total
	}
	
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
	
	func rectangleInfo(length, width int) (area, perimeter int) {
		area = length * width
		perimeter = 2 * (length + width)
		return
	}
	
	func deferExample() {
		fmt.Println("First")
		defer fmt.Println("Second (deferred)")
		defer fmt.Println("Third (deferred)")
	}
	
	func applyOperation(a, b int, operation func(int, int) int) int {
		return operation(a, b)
	}
	
	func makeMultiplier(factor int) func(int) int {
		return func(x int) int {
			return x * factor
		}
	}
	
	func factorial(n int) int {
		if n <= 1 {
			return 1
		}
		return n * factorial(n-1)
	}
	
	func isPalindrome(s string) bool {
		runes := []rune(s)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			if runes[i] != runes[j] {
				return false
			}
		}
		return true
	}
	
	func filterEven(numbers []int) []int {
		var result []int
		for _, num := range numbers {
			if num%2 == 0 {
				result = append(result, num)
			}
		}
		return result
	}




























































































































































































