package main

import (
	"fmt"
	matematicaGo "test/matematicaGo"
)

func main() {
	var valor1 float32
	var valor2 float32

	fmt.Printf("Coloque o primeiro valor:")
	fmt.Scan(&valor1)
	fmt.Printf("Coloque o primeiro valor:")
	fmt.Scan(&valor2)

	valorFinal := matematicaGo.Calcular(valor1, valor2)
	fmt.Printf("O valor final é: %v", valorFinal)

}
