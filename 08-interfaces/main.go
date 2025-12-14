package main

import "fmt"

// ===== INTERFACE DEFINITIONS =====
type Reader interface {
	Read() string
}

type Writer interface {
	Write(data string)
}

type ReadWriter interface {
	Reader
	Writer
}

type Shape interface {
	Area() float64
	Name() string
}

// ===== CONCRETE IMPLEMENTATIONS =====

// File struct
type File struct {
	Name string
}

func (f File) Read() string {
	return "Reading from file: " + f.Name
}

func (f File) Write(data string) {
	fmt.Println("[File] Writing to " + f.Name + ": " + data)
}

// MemoryBuffer struct
type MemoryBuffer struct {
	Data string
}

func (m MemoryBuffer) Read() string {
	return "Buffer contains: " + m.Data
}

func (m *MemoryBuffer) Write(data string) {
	m.Data = data
	fmt.Println("[Buffer] Data written")
}

// Circle struct
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Name() string {
	return "Circle"
}

// Rectangle struct
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Name() string {
	return "Rectangle"
}

// Triangle struct
type Triangle struct {
	Base   float64
	Height float64
}

func (t Triangle) Area() float64 {
	return (t.Base * t.Height) / 2
}

func (t Triangle) Name() string {
	return "Triangle"
}

// Logger struct
type Logger struct {
	Name string
}

func (l Logger) Read() string {
	return "Log: " + l.Name
}

func (l Logger) Write(data string) {
	fmt.Println("[Logger] " + data)
}

// ===== MAIN FUNCTION =====
func main() {
	// ===== BASIC INTERFACE USAGE =====
	fmt.Println("=== BASIC INTERFACE USAGE ===")

	file := File{Name: "data.txt"}
	displayReader(file)

	buffer := MemoryBuffer{Data: "Hello, World!"}
	displayReader(buffer)

	// ===== POLYMORPHISM =====
	fmt.Println("\n=== POLYMORPHISM ===")

	var readers []Reader
	readers = append(readers, file, buffer, Logger{Name: "app.log"})

	for i, r := range readers {
		fmt.Printf("[%d] %s\n", i, r.Read())
	}

	// ===== SHAPE INTERFACE =====
	fmt.Println("\n=== SHAPE INTERFACE ===")

	circle := Circle{Radius: 5}
	rect := Rectangle{Width: 4, Height: 3}
	tri := Triangle{Base: 4, Height: 5}

	shapes := []Shape{circle, rect, tri}

	totalArea := 0.0
	for _, shape := range shapes {
		area := shape.Area()
		fmt.Printf("%s area: %.2f\n", shape.Name(), area)
		totalArea += area
	}
	fmt.Printf("Total area: %.2f\n", totalArea)

	// ===== READ-WRITER INTERFACE =====
	fmt.Println("\n=== READ-WRITER INTERFACE ===")

	var rw ReadWriter
	rw = Logger{Name: "system"}

	fmt.Println("Read:", rw.Read())
	rw.Write("System is running")

	// ===== EMPTY INTERFACE =====
	fmt.Println("\n=== EMPTY INTERFACE ===")

	var x interface{}

	x = 42
	fmt.Printf("x = %v (type: %T)\n", x, x)

	x = "hello"
	fmt.Printf("x = %v (type: %T)\n", x, x)

	x = 3.14
	fmt.Printf("x = %v (type: %T)\n", x, x)

	x = []int{1, 2, 3}
	fmt.Printf("x = %v (type: %T)\n", x, x)

	// ===== TYPE ASSERTION =====
	fmt.Println("\n=== TYPE ASSERTION ===")

	var value interface{} = 42

	// With check
	if intVal, ok := value.(int); ok {
		fmt.Printf("Asserted int: %d\n", intVal)
	} else {
		fmt.Println("Not an int")
	}

	// Wrong type
	if strVal, ok := value.(string); ok {
		fmt.Println("Is string:", strVal)
	} else {
		fmt.Println("Not a string")
	}

	// ===== TYPE SWITCH =====
	fmt.Println("\n=== TYPE SWITCH ===")

	testValues := []interface{}{
		5,
		"golang",
		3.14,
		true,
		[]int{1, 2, 3},
	}

	for _, val := range testValues {
		printType(val)
	}

	// ===== INTERFACE AS FUNCTION PARAMETER =====
	fmt.Println("\n=== INTERFACE AS FUNCTION PARAMETER ===")

	processReader(file)
	processReader(buffer)
	processReader(Logger{Name: "test"})

	// ===== INTERFACE NIL CHECK =====
	fmt.Println("\n=== INTERFACE NIL CHECK ===")

	var nilReader Reader
	fmt.Printf("nilReader == nil: %v\n", nilReader == nil)

	nilReader = file
	fmt.Printf("nilReader == nil (after assignment): %v\n", nilReader == nil)

	// ===== MULTIPLE INTERFACE SATISFACTION =====
	fmt.Println("\n=== MULTIPLE INTERFACE SATISFACTION ===")

	logger := Logger{Name: "app"}

	// Logger satisfies both Reader and Writer
	var r Reader = logger
	var w Writer = logger

	fmt.Println("As Reader:", r.Read())
	w.Write("Test message")
}

// ===== HELPER FUNCTIONS =====

// Function accepting Reader interface
func displayReader(r Reader) {
	fmt.Println(r.Read())
}

// Function that processes Reader
func processReader(r Reader) {
	content := r.Read()
	fmt.Printf("Processing: %s\n", content)
}

// Type switch function
func printType(x interface{}) {
	switch value := x.(type) {
	case int:
		fmt.Printf("Integer: %d\n", value)
	case string:
		fmt.Printf("String: %s\n", value)
	case float64:
		fmt.Printf("Float: %.2f\n", value)
	case bool:
		fmt.Printf("Boolean: %v\n", value)
	case []int:
		fmt.Printf("Integer slice: %v\n", value)
	default:
		fmt.Printf("Unknown type: %T\n", x)
	}
}

// Generic function using empty interface
func printValue(x interface{}) {
	fmt.Printf("Value: %v (Type: %T)\n", x, x)
}
