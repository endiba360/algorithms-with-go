package solutions

// NumInList will return true if num is in the
// list slice, and false otherwise.
func NumInList(list []int, target int) bool {
	for _, num := range list {
		if num == target {
			return true
		}
	}
	return false
}
