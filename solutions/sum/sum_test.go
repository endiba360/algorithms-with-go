package solutions

import "testing"

func TestSum(t *testing.T) {
	// Casos de prueba
	casos := []struct {
		name  string
		input []int
		want  int
	}{
		{
			name:  "Suma Positiva Basica",
			input: []int{1, 2, 3, 4, 5},
			want:  15,
		},
		{
			name:  "Suma con Ceros",
			input: []int{10, 0, 20, 0},
			want:  30,
		},
		{
			name:  "Suma con Negativos",
			input: []int{5, -5, 10},
			want:  10,
		},
		{
			name:  "Lista Vacia (Caso Limite)",
			input: []int{},
			want:  0,
		},
		{
			name:  "Lista Nil (Caso Limite)",
			input: nil,
			want:  0,
		},
	}

	// Iteramos sobre todos los casos de prueba definidos
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			got := Sum(c.input)

			if got != c.want {
				t.Errorf("Sum(%v) == %d, se esperaba %d", c.input, got, c.want)
			}
		})
	}
}
