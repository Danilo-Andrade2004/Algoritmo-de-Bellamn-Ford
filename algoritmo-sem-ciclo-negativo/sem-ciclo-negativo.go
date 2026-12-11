package sem_ciclo_negativo

import (
	"fmt"
	"os"
)

func Sem_ciclo_negativo() {

	arquivo, erro := os.Open("algoritmo-sem-ciclo-negativo/dados_grafo.txt")
	if erro != nil {
		fmt.Println("O arquivo não existe!")
	}
	defer arquivo.Close()
	
	vertices := make([]string, 10)
	
	for i := range vertices {
    	fmt.Fscan(arquivo, &vertices[i])
	}
	
	arestas := make([][]int, 17)
	
	for i := range arestas {
    	arestas[i] = make([]int, 3)
    	fmt.Fscan(arquivo, &arestas[i][0], &arestas[i][1], &arestas[i][2])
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