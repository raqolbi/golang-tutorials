package main

import "fmt"

func main() {
	// ===== MAP DECLARATION =====
	fmt.Println("=== MAP DECLARATION ===")

	// Declare and initialize with make
	person := make(map[string]string)
	fmt.Println("Empty map:", person)

	// Declare with initial values
	scores := map[string]int{
		"Alice":   90,
		"Bob":     85,
		"Charlie": 95,
	}
	fmt.Println("Scores map:", scores)

	// ===== ADD AND MODIFY =====
	fmt.Println("\n=== ADD AND MODIFY ===")

	person["name"] = "John"
	person["email"] = "john@example.com"
	person["city"] = "New York"
	fmt.Println("Person after additions:", person)

	// Modify existing
	person["city"] = "Los Angeles"
	fmt.Println("After modifying city:", person)

	// ===== ACCESS VALUES =====
	fmt.Println("\n=== ACCESS VALUES ===")

	name := person["name"]
	fmt.Println("Name:", name)

	// Access non-existent key (returns zero value)
	unknown := person["phone"]
	fmt.Printf("Phone (not exists): \"%s\"\n", unknown)

	// Check if key exists
	if email, exists := person["email"]; exists {
		fmt.Println("Email found:", email)
	}

	if phone, exists := person["phone"]; exists {
		fmt.Println("Phone found:", phone)
	} else {
		fmt.Println("Phone not found (but map access returned:", phone, ")")
	}

	// ===== DELETE KEYS =====
	fmt.Println("\n=== DELETE KEYS ===")

	person["phone"] = "555-1234"
	fmt.Println("Before delete:", person)

	delete(person, "phone")
	fmt.Println("After delete:", person)

	// ===== LENGTH =====
	fmt.Println("\n=== LENGTH ===")
	fmt.Println("Length of scores:", len(scores))

	// ===== ITERATE MAPS =====
	fmt.Println("\n=== ITERATE MAPS ===")

	fmt.Println("Iterate key-value:")
	for key, value := range scores {
		fmt.Printf("  %s: %d\n", key, value)
	}

	fmt.Println("\nIterate keys only:")
	for key := range scores {
		fmt.Printf("  %s\n", key)
	}

	fmt.Println("\nIterate values only:")
	for _, value := range scores {
		fmt.Printf("  %d\n", value)
	}

	// ===== MAP WITH DIFFERENT TYPES =====
	fmt.Println("\n=== MAP WITH DIFFERENT TYPES ===")

	// Map with int keys
	frequencies := map[int]int{
		1: 5,
		2: 10,
		3: 3,
	}
	fmt.Println("Frequencies:", frequencies)

	// Map with struct values
	type User struct {
		Name string
		Age  int
	}

	users := map[string]User{
		"user1": {Name: "Alice", Age: 25},
		"user2": {Name: "Bob", Age: 30},
	}

	fmt.Println("Users map:")
	for key, user := range users {
		fmt.Printf("  %s: %s (%d years old)\n", key, user.Name, user.Age)
	}

	// Access struct field
	fmt.Printf("user1 name: %s\n", users["user1"].Name)

	// ===== NESTED MAPS =====
	fmt.Println("\n=== NESTED MAPS ===")

	contacts := make(map[string]map[string]string)

	contacts["person1"] = make(map[string]string)
	contacts["person1"]["email"] = "p1@example.com"
	contacts["person1"]["phone"] = "123-456"

	contacts["person2"] = map[string]string{
		"email": "p2@example.com",
		"phone": "789-012",
	}

	fmt.Println("Contacts:")
	for person, info := range contacts {
		fmt.Printf("  %s:\n", person)
		for key, value := range info {
			fmt.Printf("    %s: %s\n", key, value)
		}
	}

	// ===== HELPER FUNCTIONS =====
	fmt.Println("\n=== HELPER FUNCTIONS ===")

	// Count frequency
	words := []string{"go", "rust", "go", "python", "rust", "go"}
	freq := countFrequency(words)
	fmt.Printf("Word frequency of %v:\n  %v\n", words, freq)

	// Filter map
	allScores := map[string]int{
		"Alice":   90,
		"Bob":     55,
		"Charlie": 80,
		"David":   65,
		"Eve":     95,
	}
	passingScores := filterMap(allScores, 70)
	fmt.Printf("Scores >= 70: %v\n", passingScores)

	// Merge maps
	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"b": 20, "c": 3}
	merged := mergeMaps(map1, map2)
	fmt.Printf("Merged %v and %v: %v\n", map1, map2, merged)
}

// Count frequency of words
func countFrequency(words []string) map[string]int {
	freq := make(map[string]int)
	for _, word := range words {
		freq[word]++
	}
	return freq
}

// Filter map by minimum value
func filterMap(m map[string]int, minValue int) map[string]int {
	result := make(map[string]int)
	for key, value := range m {
		if value >= minValue {
			result[key] = value
		}
	}
	return result
}

// Merge two maps (map2 overwrites map1)
func mergeMaps(map1, map2 map[string]int) map[string]int {
	result := make(map[string]int)
	for key, value := range map1 {
		result[key] = value
	}
	for key, value := range map2 {
		result[key] = value
	}
	return result
}
