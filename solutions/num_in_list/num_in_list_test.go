package solutions

import "testing"

// TestNumInList es la funcion de prueba unitaria para NumInList
func TestNumInList(t *testing.T) {
	// Definimos una estructura anonima para nuestros casos de prueba
	casos := []struct {
		name   string // Nombre del caso
		list   []int  // Lista de entrada
		target int    // Numero a buscar
		want   bool   // Resultado esperado
	}{
		{
			name:   "Encontrado al inicio",
			list:   []int{10, 20, 30, 40},
			target: 10,
			want:   true,
		}, {
			name:   "Encontrado en medio",
			list:   []int{1, 5, 9, 12, 15},
			target: 9,
			want:   true,
		}, {
			name:   "No encontrado",
			list:   []int{5, 6, 7},
			target: 4,
			want:   false,
		}, {
			name:   "Lista vacia",
			list:   []int{},
			target: 50,
			want:   false,
		}, {
			name:   "Encontrado al final",
			list:   []int{100, 101, 102},
			target: 102,
			want:   true,
		},
	}
	// Iteramos sobre todos los casos de prueba definidos
	for _, c := range casos {
		// Ejecutamos cada caso de prueba de forma independiente
		t.Run(c.name, func(t *testing.T) {
			// Ejecutamos la funcion del algoritmo
			got := NumInList(c.list, c.target)
			// Verificamos resultado obtenido
			if got != c.want {
				t.Errorf("NumInList(%v, %d) == %t, se esperaba %t", c.list, c.target, got, c.want)
			}
		})
	}
}
