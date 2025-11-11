package solutions

import "testing"

func TestDecToBase(t *testing.T) {
	casos := []struct {
		name string
		dec  int
		base int
		want string
	}{
		{"Base10 -> Hex E", 14, 16, "E"},
		{"Base10 -> Hex 1A", 26, 16, "1A"},
		{"Base10 -> Binary 1110", 14, 2, "1110"},
		{"Base10 -> Octal 16", 14, 8, "16"},
		{"Zero Input", 0, 10, "0"},
		{"Small Input", 1, 2, "1"},
		{"Larger Base", 1234, 12, "86A"},
	}

	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			got := DecToBase(c.dec, c.base)

			if got != c.want {
				t.Errorf("DecToBase(%d, %d) = %q, want %q", c.dec, c.base, got, c.want)
			}
		})
	}
}
