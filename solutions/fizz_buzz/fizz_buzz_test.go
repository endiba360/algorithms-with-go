package solutions

import "testing"

func TestFizzBuzz(t *testing.T) {
	casos := []struct {
		name  string
		input int
		want  string
	}{
		{
			name:  "Caso Basico (N=5)",
			input: 5,
			want:  "1, 2, Fizz, 4, Buzz",
		},
		{
			name:  "Multiplo de 15 (N=15)",
			input: 15,
			want:  "1, 2, Fizz, 4, Buzz, Fizz, 7, 8, Fizz, Buzz, 11, Fizz, 13, 14, FizzBuzz",
		},
		{
			name:  "Caso Limite (N=1)",
			input: 1,
			want:  "1",
		},
		{
			name:  "Caso Limite (N=0)",
			input: 0,
			want:  "",
		},
	}

	for _, c := range casos {
		// Ejecutamos cada caso de prueba de forma independiente
		t.Run(c.name, func(t *testing.T) {
			// Ejecutamos la funcion del algoritmo
			got := FizzBuzz(c.input)
			// Verificamos resultado obtenido
			if got != c.want {
				t.Errorf("FizzBuzz(%d) returned:\nGot: %q\nWant: %q", c.input, got, c.want)
			}
		})
	}
}
