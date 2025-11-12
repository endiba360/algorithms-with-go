package solutions

import "testing"

func TestBaseToDecimal(t *testing.T) {
	casos := []struct {
		name  string
		input string
		base  int
		want  int
	}{
		{"Hex E -> Base10", "E", 16, 14},
		{"Hex 1A -> Base10", "1A", 16, 26},
		{"Binary 1110 -> Base10", "1110", 2, 14},
		{"Octal 16 -> Base10", "14", 8, 12},
		{"Zero Input", "0", 10, 0},
		{"Small Input", "1", 2, 1},
		{"Larger Base", "86A", 12, 1234},
	}

	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			got := BaseToDecimal(c.input, c.base)

			if got != c.want {
				t.Errorf("BaseToDecimal(%v, %d) = %v, want %v", c.input, c.base, got, c.want)
			}
		})
	}
}
