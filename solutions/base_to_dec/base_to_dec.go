package solutions

// BaseToDecimal takes in a number and the base it is currently
// in and returns the decimal equivalent as an integer.
// Eg:
// BaseToDec("E", 16) => 14
// BaseToDec("1110", 2) => 14
func BaseToDecimal(s string, base int) int {
	const charset = "0123456789ABCDEF"
	result := 0
	multiplier := 1

	for i := len(s) - 1; i >= 0; i-- {
		index := -1
		for j, char := range charset {
			if char == rune(s[i]) {
				index = j
				break
			}
		}
		result = result + index*multiplier
		multiplier = multiplier * base
	}
	return result
}
