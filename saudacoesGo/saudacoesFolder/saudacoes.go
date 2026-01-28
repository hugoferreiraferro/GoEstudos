package saudacoesfolder

import "fmt"

func Hello(name string) string {
	// Sprintf cria a string e "devolve" ela para a variável mensagem
	return fmt.Sprintf("Olá, %v. Bem-vindo(a)!", name)
}
