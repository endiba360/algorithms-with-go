package solutions

import "fmt"

// Reverse will return the provided word or phrase in reverse
func Reverse(word string) string {
	var reversed_word string
	runes := []rune(word)

	for i := 0; i < len(runes); i++ {
		reversed_word = string(runes[i]) + reversed_word
	}
	
	fmt.Printf("This is the reversed of %q: %v\n", word, reversed_word)
	return reversed_word
}
