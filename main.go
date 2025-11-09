package main

import (
	"fmt"

	solutions "github.com/endiba360/algorithmswithgo/solutions/num_in_list"
)

func main() {
	fmt.Println("---- Algorithms with Go ----")
	fmt.Println("----------------------------")
	// Find Numb in List
	lista := []int{10, 25, 30, 45}
	objetivo1 := 30 // Si esta
	objetivo2 := 99 // No esta

	encontrado1 := solutions.NumInList(lista, objetivo1)
	fmt.Printf("Buscando %d en %v: Resultado -> %t\n", objetivo1, lista, encontrado1)

	encontrado2 := solutions.NumInList(lista, objetivo2)
	fmt.Printf("Buscando %d en %v: Resultado -> %t\n", objetivo2, lista, encontrado2)
	fmt.Println("----------------------------")
}
