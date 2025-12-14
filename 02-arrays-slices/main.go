package main

import "fmt"

func main() {
	// ===== ARRAYS =====
	fmt.Println("=== ARRAYS ===")

	// Declare array with fixed size
	var numbers [5]int
	fmt.Println("Empty array:", numbers)

	// Initialize array with values
	colors := [3]string{"red", "green", "blue"}
	fmt.Println("Colors array:", colors)

	// Auto-size array
	items := [...]int{10, 20, 30, 40, 50}
	fmt.Println("Items array:", items)

	// Access array elements
	fmt.Println("First color:", colors[0])
	fmt.Println("Length of colors:", len(colors))

	// Modify array element
	colors[1] = "yellow"
	fmt.Println("Modified colors:", colors)

	// Iterate array with index
	fmt.Println("\nIterating with index:")
	for i := 0; i < len(colors); i++ {
		fmt.Printf("  [%d] = %s\n", i, colors[i])
	}

	// Iterate array with range
	fmt.Println("\nIterating with range:")
	for index, value := range items {
		fmt.Printf("  [%d] = %d\n", index, value)
	}

	// ===== SLICES =====
	fmt.Println("\n=== SLICES ===")

	// Declare slice (no size specified)
	var fruits []string
	fmt.Println("Empty slice:", fruits)

	// Initialize slice with values
	animals := []string{"dog", "cat", "bird"}
	fmt.Println("Animals slice:", animals)

	// Using make function
	numbers2 := make([]int, 5)
	fmt.Println("Slice with make (length 5):", numbers2)

	// Make with capacity
	numbers3 := make([]int, 3, 10)
	fmt.Printf("Slice with length 3, capacity 10: len=%d, cap=%d\n", len(numbers3), cap(numbers3))

	// ===== SLICE OPERATIONS =====
	fmt.Println("\n=== SLICE OPERATIONS ===")

	nums := []int{1, 2, 3, 4, 5}
	fmt.Println("Original slice:", nums)

	// Slicing
	fmt.Println("nums[1:3]:", nums[1:3])       // [2 3]
	fmt.Println("nums[:2]:", nums[:2])         // [1 2]
	fmt.Println("nums[2:]:", nums[2:])         // [3 4 5]

	// Append single element
	nums = append(nums, 6)
	fmt.Println("After append(nums, 6):", nums)

	// Append multiple elements
	nums = append(nums, 7, 8, 9)
	fmt.Println("After append(nums, 7, 8, 9):", nums)

	// Append from another slice
	more := []int{10, 11}
	nums = append(nums, more...)
	fmt.Println("After append(nums, more...):", nums)

	// ===== COPY SLICE =====
	fmt.Println("\n=== COPY SLICE ===")
	original := []int{1, 2, 3, 4, 5}
	copied := make([]int, len(original))
	copy(copied, original)

	fmt.Println("Original:", original)
	fmt.Println("Copied:", copied)

	// Modify copy (original unchanged)
	copied[0] = 999
	fmt.Println("After modifying copy:")
	fmt.Println("Original:", original)
	fmt.Println("Copied:", copied)

	// ===== SLICING FROM ARRAY =====
	fmt.Println("\n=== SLICING FROM ARRAY ===")
	arr := [6]int{10, 20, 30, 40, 50, 60}
	slice1 := arr[1:4]
	fmt.Println("Array:", arr)
	fmt.Println("Slice from array [1:4]:", slice1)

	// Modify through slice
	slice1[0] = 999
	fmt.Println("After slice1[0] = 999:")
	fmt.Println("Array:", arr)
	fmt.Println("Slice:", slice1)

	// ===== ITERATE SLICES =====
	fmt.Println("\n=== ITERATE SLICES ===")
	words := []string{"go", "is", "awesome"}

	fmt.Println("With index:")
	for i, word := range words {
		fmt.Printf("  [%d] = %s\n", i, word)
	}

	fmt.Println("Without index:")
	for _, word := range words {
		fmt.Printf("  - %s\n", word)
	}

	// ===== HELPER FUNCTIONS =====
	fmt.Println("\n=== HELPER FUNCTIONS ===")

	// Find max value
	numbers4 := []int{5, 2, 9, 1, 7, 3}
	max := findMax(numbers4)
	fmt.Printf("Max in %v: %d\n", numbers4, max)

	// Filter even numbers
	numbers5 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := filterEven(numbers5)
	fmt.Printf("Even numbers from %v: %v\n", numbers5, evens)

	// Check if contains
	contains := contains([]int{1, 2, 3, 4, 5}, 3)
	fmt.Printf("Contains 3: %v\n", contains)

	// Find index
	idx := indexOf([]string{"apple", "banana", "orange"}, "banana")
	fmt.Printf("Index of 'banana': %d\n", idx)
}

// Find maximum value in slice
func findMax(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	max := nums[0]
	for _, num := range nums {
		if num > max {
			max = num
		}
	}
	return max
}

// Filter even numbers
func filterEven(nums []int) []int {
	var result []int
	for _, num := range nums {
		if num%2 == 0 {
			result = append(result, num)
		}
	}
	return result
}

// Check if slice contains value
func contains(nums []int, target int) bool {
	for _, num := range nums {
		if num == target {
			return true
		}
	}
	return false
}

// Find index of string in slice
func indexOf(slice []string, target string) int {
	for i, value := range slice {
		if value == target {
			return i
		}
	}
	return -1
}
