package solutions

import "testing"

func TestReverse(t *testing.T) {
	casos := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "Básico",
			input: "hola",
			want:  "aloh",
		},
		{
			name:  "Palabra Larga",
			input: "algoritmo",
			want:  "omtirogla",
		},
		{
			name:  "Unicode (Runas)",
			input: "Go está genial",
			want:  "laineg átse oG",
		},
		{
			name:  "Vacío",
			input: "",
			want:  "",
		},
	}

	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			got := Reverse(c.input)
			if got != c.want {
				t.Errorf("Reverse(%q) == %q, se esperaba %q", c.input, got, c.want)
			}
		})
	}
}
