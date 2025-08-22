package menu

import (
	"calc/operacao"
	"fmt"
)

func Escolher(a int) int {
	switch a {
	case 1:
		somar := operacao.Soma(3, 4)
		fmt.Printf("O Resultado da soma eh: %d", somar)
		return 1
	case 2:
		subtrair := operacao.Subtracao(3, 4)
		fmt.Printf("O Resultado da subtracao eh: %d", subtrair)
		return 1
	case 3:
		multiplicar := operacao.Multiplicacao(3, 4)
		fmt.Printf("O Resultado da multiplicacao eh: %d", multiplicar)
		return 1

	case 4:
		dividir := operacao.Divisao(3, 4)
		fmt.Printf("O Resultado da Divisao eh: %d", dividir)
		return 1
	default:
		fmt.Println("Essa Opcao não existe")
		return 0
	}

}
