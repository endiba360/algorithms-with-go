package solutions

import "fmt"

// Given a list of numbers sum them all up and return the sum
func Sum(list []int) int {
	var result int

	for i := 0; i < len(list); i++ {
		result += list[i]
	}

	fmt.Printf("This is the resulting sum of the list %d: %v\n", list, result)
	return result
}
