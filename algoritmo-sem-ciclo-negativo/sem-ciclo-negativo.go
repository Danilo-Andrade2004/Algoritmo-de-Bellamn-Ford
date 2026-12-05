package sem_ciclo_negativo

import "fmt"

func Sem_ciclo_negativo() {

	vertices := []string{
		"LAGOA_DA_PALHA",
		"OLHO_D'ÁGUA",
		"ALTO_DO_JUÁ",
		"LAGOA_DO_CIPÓ",
		"JUREMA",
		"LAGOA_DO_PEIXE",
		"MANDÚ",
		"BOQUEIRÃO",
		"PAPAGAIOS",
		"TANQUE_DO_CHAPÉU",
	}

	arestas := [][]int{
		{0, 1, 3},
		{0, 2, -3},
		{1, 3, 3},
		{2, 6, 4},
		{3, 5, 7},
		{4, 2, 8},
		{5, 4, 6},
		{6, 7, 3},
		{7, 9, 5},
		{7, 0, 7},
		{9, 8, -2},
		{8, 6, 1},
	}

	infinito := 999999

	distancias := []int{
		0, infinito, infinito, infinito, infinito,
		infinito, infinito, infinito, infinito, infinito,
	}

	predecessores := []int{-1, -1, -1, -1, -1, -1, -1, -1, -1, -1}

	for i := 0; i < len(vertices)-1; i++ {
		for j := 0; j < len(arestas); j++ {
			u := arestas[j][0]
			v := arestas[j][1]
			peso := arestas[j][2]

			if distancias[u] != infinito && distancias[u]+peso < distancias[v] {
				distancias[v] = distancias[u] + peso
				predecessores[v] = u
			}
		}
	}

	destino := 9
	caminho := []int{}

	atual := destino

	for atual != -1 {
		caminho = append(caminho, atual)
		atual = predecessores[atual]
	}

	fmt.Println("Menor caminho:")
	for i := len(caminho) - 1; i >= 0; i-- {
		fmt.Print(vertices[caminho[i]])
		if i > 0 {
			fmt.Print(" -> ")
		}
	}

	fmt.Println("\nDistância total:", distancias[destino], "KM")
}