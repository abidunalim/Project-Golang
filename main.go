// arrays_slices_maps.go
package main

import "fmt"

func main() {
	// Array
	var numbers [3]int = [3]int{1, 2, 3}

	// Slice (lebih fleksibel)
	fruits := []string{"apple", "banana", "orange"}
	fruits = append(fruits, "grape")

	// Map
	person := map[string]interface{}{
		"name": "Alice",
		"age":  30,
	}

	fmt.Println(numbers, fruits, person)
}
