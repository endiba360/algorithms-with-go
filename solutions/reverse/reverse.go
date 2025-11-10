package solutions

import "fmt"

// Reverse will return the provided word or phrase in reverse
func Reverse(word string) string {
	var reversed_word string
	runes := []rune(word)

	i := 0
	j := len(runes) - 1

	for i < j {
		runes[i], runes[j] = runes[j], runes[i]
		i++
		j--
	}

	reversed_word = string(runes)
	fmt.Printf("This is the reversed of %q: %v\n", word, reversed_word)
	return reversed_word
}
