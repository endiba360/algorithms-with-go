package main

import (
	"fmt"

	solutions "github.com/endiba360/algorithmswithgo/solutions/base_to_dec"
	// solutions "github.com/endiba360/algorithmswithgo/solutions/dec_to_base"
	// solutions "github.com/endiba360/algorithmswithgo/solutions/num_in_list"
	// solutions "github.com/endiba360/algorithmswithgo/solutions/sum"
	// solutions "github.com/endiba360/algorithmswithgo/solutions/reverse"
	// solutions "github.com/endiba360/algorithmswithgo/solutions/fizz_buzz"
)

func main() {
	fmt.Println("---- Algorithms with Go ----")
	fmt.Println("----------------------------")
	// Find Numb in List
	// lista := []int{10, 25, 30, 45}
	// objetivo1 := 30 // Si esta
	// objetivo2 := 99 // No esta

	// encontrado1 := solutions.NumInList(lista, objetivo1)
	// fmt.Printf("Buscando %d en %v: Resultado -> %t\n", objetivo1, lista, encontrado1)

	// encontrado2 := solutions.NumInList(lista, objetivo2)
	// fmt.Printf("Buscando %d en %v: Resultado -> %t\n", objetivo2, lista, encontrado2)
	// fmt.Println("----------------------------")

	// Sum all numbers in a list
	// solutions.Sum([]int{1, 2, 3, 4, 5}) // 15
	// solutions.Sum([]int{3,3}) // 6
	// solutions.Sum([]int{3,5,3,5,3}) // 19
	// solutions.Sum([]int{4,2,22,-10,8}) // 26
	// solutions.Sum(nil) // 0
	// solutions.Sum([]int{}) // 0

	// Reverse a string
	// solutions.Reverse("otto")               // otto
	// solutions.Reverse("anita lava la tina") // anita lava la tina
	// solutions.Reverse("cat")                // tac

	// FizzBuzz
	// solutions.FizzBuzz(5)
	// solutions.FizzBuzz(10)
	// solutions.FizzBuzz(15)

	// Decimal to another base
	// fmt.Println(solutions.DecToBase(10, 2))
	// fmt.Println(solutions.DecToBase(22, 8))
	// fmt.Println(solutions.DecToBase(255, 16))

	// Another base to decimal
	fmt.Println(solutions.BaseToDecimal("FF", 16))
	fmt.Println(solutions.BaseToDecimal("1110", 2))
	fmt.Println(solutions.BaseToDecimal("E", 16))
	fmt.Println(solutions.BaseToDecimal("14", 8))
	fmt.Println("----------------------------")
}
