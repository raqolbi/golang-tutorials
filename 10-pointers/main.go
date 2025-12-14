package main

import "fmt"

// Counter struct
type Counter struct {
	Value int
}

// Value receiver - modifies copy
func (c Counter) IncrementValue() {
	c.Value++
}

// Pointer receiver - modifies original
func (c *Counter) IncrementPointer() {
	c.Value++
}

func main() {
	// ===== POINTER BASICS =====
	fmt.Println("=== POINTER BASICS ===")

	x := 10
	ptr := &x  // Address-of operator

	fmt.Printf("Variable x: %d\n", x)
	fmt.Printf("Pointer ptr: %p\n", ptr)
	fmt.Printf("Dereferenced *ptr: %d\n", *ptr)

	// ===== MODIFYING THROUGH POINTER =====
	fmt.Println("\n=== MODIFYING THROUGH POINTER ===")

	*ptr = 20
	fmt.Printf("After *ptr = 20:\n")
	fmt.Printf("Variable x: %d\n", x)
	fmt.Printf("Dereferenced *ptr: %d\n", *ptr)

	// ===== POINTER TYPES =====
	fmt.Println("\n=== POINTER TYPES ===")

	var intPtr *int
	var strPtr *string
	var floatPtr *float64

	fmt.Printf("intPtr == nil: %v\n", intPtr == nil)
	fmt.Printf("strPtr == nil: %v\n", strPtr == nil)
	fmt.Printf("floatPtr == nil: %v\n", floatPtr == nil)

	// ===== POINTERS AND FUNCTIONS =====
	fmt.Println("\n=== POINTERS AND FUNCTIONS ===")

	num := 5
	fmt.Printf("Before increment: %d\n", num)
	increment(&num)
	fmt.Printf("After increment(&num): %d\n", num)

	// ===== POINTER TO STRUCT =====
	fmt.Println("\n=== POINTER TO STRUCT ===")

	// ===== POINTER RECEIVER METHODS =====
	fmt.Println("\n=== POINTER RECEIVER METHODS ===")

	counter := Counter{Value: 0}
	fmt.Printf("Initial: %d\n", counter.Value)

	counter.IncrementValue()
	fmt.Printf("After IncrementValue (value receiver): %d\n", counter.Value)

	counter.IncrementPointer()
	fmt.Printf("After IncrementPointer (pointer receiver): %d\n", counter.Value)

	counter.IncrementPointer()
	fmt.Printf("After IncrementPointer again: %d\n", counter.Value)

	// ===== RETURN POINTER FROM FUNCTION =====
	fmt.Println("\n=== RETURN POINTER FROM FUNCTION ===")

	ptr2 := createValue()
	fmt.Printf("Value: %d\n", *ptr2)

	ptr3 := createPerson()
	fmt.Printf("Person: %s, age %d\n", ptr3.Name, ptr3.Age)

	// ===== SLICE HANDLING (REFERENCE TYPE) =====
	fmt.Println("\n=== SLICE HANDLING (REFERENCE TYPE) ===")

	nums := []int{1, 2, 3, 4, 5}
	fmt.Printf("Original slice: %v\n", nums)

	modifySlice(nums)
	fmt.Printf("After modifySlice: %v\n", nums)

	// ===== POINTER SWAPPING =====
	fmt.Println("\n=== POINTER SWAPPING ===")

	a := 10
	b := 20

	fmt.Printf("Before swap: a=%d, b=%d\n", a, b)
	swap(&a, &b)
	fmt.Printf("After swap: a=%d, b=%d\n", a, b)

	// ===== POINTER TO POINTER =====
	fmt.Println("\n=== POINTER TO POINTER ===")

	value := 100
	ptr1 := &value
	ptr2ptr := &ptr1

	fmt.Printf("value: %d\n", value)
	fmt.Printf("*ptr1: %d\n", *ptr1)
	fmt.Printf("**ptr2ptr: %d\n", **ptr2ptr)

	// Modify through pointer to pointer
	**ptr2ptr = 200
	fmt.Printf("After **ptr2ptr = 200: value=%d\n", value)

	// ===== SLICES ARE REFERENCES =====
	fmt.Println("\n=== SLICES ARE REFERENCES ===")

	slice1 := []int{10, 20, 30}
	slice2 := slice1

	slice2[0] = 999
	fmt.Printf("slice1: %v (modified because slices share data)\n", slice1)
	fmt.Printf("slice2: %v\n", slice2)

	// ===== MAPS ARE REFERENCES =====
	fmt.Println("\n=== MAPS ARE REFERENCES ===")

	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map1

	map2["a"] = 999
	fmt.Printf("map1: %v (modified because maps share data)\n", map1)
	fmt.Printf("map2: %v\n", map2)
}

// ===== FUNCTION DEFINITIONS =====

// Increment using pointer
func increment(ptr *int) {
	*ptr++
}

// Swap values through pointers
func swap(a, b *int) {
	*a, *b = *b, *a
}

// Return pointer to new value
func createValue() *int {
	x := 42
	return &x
}

// Return pointer to struct
func createPerson() *struct {
	Name string
	Age  int
} {
	return &struct {
		Name string
		Age  int
	}{
		Name: "Bob",
		Age:  25,
	}
}

// Modify slice
func modifySlice(s []int) {
	s[0] = 999
}
