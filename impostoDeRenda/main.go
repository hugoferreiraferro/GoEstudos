package main

import (
	"fmt"
	impostoDeRendaGo "main/impostoDeRendaGo"
)

func main() {
	var name string
	var salarioBruto float32
	var impostoDeRenda float32

	fmt.Printf("Qual o seu nome senhor/a? ")
	fmt.Scan(&name)

	fmt.Printf("Sua renda mensal bruta: ")
	fmt.Scan(&salarioBruto)
	if salarioBruto <= 0 {
		fmt.Print("Por favor, valores negativos ou zeros não são aceitos")
		return
	}

	impostoDeRenda = impostoDeRendaGo.ImpostoDeRenda(salarioBruto)
	fmt.Printf("O total do seu imposto de renda é: %.2f", impostoDeRenda)

}
