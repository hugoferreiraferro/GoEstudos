package matematicaGo

import "fmt"

func ImpostoDeRenda(rendaMensalBruta float32) float32 {

	var deducoes float32
	var dependentesCpf int
	var respostaPensao string
	var pensao float32
	var bc float32 //base de cálculo
	var impostoBt float32
	var redutor float32 = 0
	var aliquota float32
	var parcelaDeduzir float32

	if rendaMensalBruta < 5000 { //calculo do redutor
		fmt.Print("O senhor está isento do imposto de renda")
		return 0
	} else if rendaMensalBruta < 7350.00 {
		fmt.Print("O senhor irá receber um redutor")
		redutor = 978.62 - (0.13345 * rendaMensalBruta)
	}

	deducoes += calcularINSS(rendaMensalBruta)

	fmt.Print("Quantas pessoas sâo dependentes de sua pessoa? ")
	fmt.Scan(&dependentesCpf)
	deducoes += calcularDependentesCpf(dependentesCpf)

	fmt.Printf("Você paga alguma pensão? s/n ")
	fmt.Scan(&respostaPensao)

	if respostaPensao == "s" {
		fmt.Printf("Qual o valor da pensão total? ")
		fmt.Scan(&pensao)
		deducoes += pensao
	}

	bc = rendaMensalBruta - deducoes

	if bc > 2428.81 && bc < 2826.65 {
		aliquota = 0.075
		parcelaDeduzir = 182.16
	} else if bc < 3751.05 {
		aliquota = 0.15
		parcelaDeduzir = 394.16
	} else if bc < 4664.68 {
		aliquota = 0.225
		parcelaDeduzir = 675.49
	} else if bc > 4664.68 {
		aliquota = 0.275
		parcelaDeduzir = 908.73
	}

	impostoBt = impostoBruto(aliquota, bc, parcelaDeduzir)
	impostoFinal := impostoBt - redutor

	return impostoFinal
}

/* -------------------- funções --------------------- */

func calcularINSS(rendaMensalBruta float32) float32 {
	var inss float32
	if rendaMensalBruta <= 1621.00 {
		inss = (rendaMensalBruta * 0.075) - 0.00
		return inss
	}
	if rendaMensalBruta < 2902.84 {
		inss = (rendaMensalBruta * 0.09) - 24.32
		return inss
	}
	if rendaMensalBruta < 4354.28 {
		inss = (rendaMensalBruta * 0.12) - 111.40
		return inss
	}
	if rendaMensalBruta < 8475.55 {
		inss = (rendaMensalBruta * 0.14) - 198.49
		return inss
	}
	inss = 988.09
	return inss

}

func calcularDependentesCpf(quantidadeCpf int) float32 {
	var deduçãoCpf float32
	deduçãoCpf = float32(quantidadeCpf) * 189.59
	return deduçãoCpf
}

func calcularAlicota(bc float32) float32 {
	if bc > 2428.81 && bc < 2826.65 {

	}

	return 0
}

func impostoBruto(aliquota float32, bc float32, parcelaDeduzir float32) float32 {
	impostoBruto := (bc * aliquota) - parcelaDeduzir

	return impostoBruto
}
