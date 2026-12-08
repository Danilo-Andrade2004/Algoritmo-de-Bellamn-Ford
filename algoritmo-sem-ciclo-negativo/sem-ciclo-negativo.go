package sem_ciclo_negativo

import "fmt"

func Sem_ciclo_negativo() {

	vertices := []string{
		"OLHO_D'ÁGUA",
		"LAGOA_DA_PALHA",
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
		{0, 3, 3},
		{1, 0, 3},
		{1, 2,-3},
		{1, 6, 8},
		{2, 4, 8},
		{2, 5,12},
		{2, 6, 4},
		{3, 1, 6},
		{4, 6,10},
		{5, 3, 7},
		{5, 4, 6},
		{6, 7, 5},
		{6, 9,-2},
		{7, 1, 7},
		{7, 9, 5},
		{8, 6, 1},
		{9, 8, 1},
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

	cicloNegativo := false
	
	for j := 0; j < len(arestas); j++ {
    	u := arestas[j][0]
     	v := arestas[j][1]
      	peso := arestas[j][2]
	
    	if distancias[u] != infinito && distancias[u]+peso < distancias[v] {
        	fmt.Println("Aresta problemática:", vertices[u], "->", vertices[v])
         	fmt.Println("Distância atual:", distancias[v])
          	fmt.Println("Nova distância:", distancias[u]+peso)
	
        	cicloNegativo = true
        	break
    	}
	}
	
	if cicloNegativo {
    	fmt.Println("O grafo possui um ciclo negativo!")
    	return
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