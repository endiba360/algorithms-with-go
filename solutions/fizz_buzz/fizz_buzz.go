package solutions

import (
	"fmt"
	"strings"
)

// FizzBuzz will print out all of the numbers
// from 1 to N replacing any divisible by 3
// with "Fizz", and any divisible by 5 with "Buzz"
// and any divisible by both with "Fizz Buzz".
func FizzBuzz(n int) string {
	if n <= 0 {
		return ""
	}

	var sb strings.Builder

	for i := 1; i <= n; i++ {
		output := ""
		if i%3 == 0 && i%5 == 0 {
			output = "FizzBuzz"
		} else if i%3 == 0 {
			output = "Fizz"
		} else if i%5 == 0 {
			output = "Buzz"
		} else {
			output = fmt.Sprint(i)
		}

		sb.WriteString(output)

		if i < n {
			fmt.Print(output, ", ")
			sb.WriteString(", ")
		} else {
			fmt.Println(output)
		}
	}
	
	return sb.String()
}
