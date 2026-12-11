package menor_caminho_por_todos_os_vertices

import (
	"fmt"
	"os"
)

func Menor_caminho_por_todos_os_vertices() {

	arquivo, erro := os.Open("menor-caminho-por-todos-os-vertices/dados_grafo.txt")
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

	melhorCusto := 999999
	melhorCaminho := []int{}

	visitados := make([]bool, len(vertices))

	visitados[0] = true

	caminho := []int{0}

	var buscar func(int, int)

	buscar = func(atual int, custo int) {

		if atual == 9 {

			if len(caminho) == len(vertices) && custo < melhorCusto {
				melhorCusto = custo
				melhorCaminho = append([]int{}, caminho...)
			}

			return
		}

		for j := 0; j < len(arestas); j++ {

			u := arestas[j][0]
			v := arestas[j][1]
			peso := arestas[j][2]

			if u == atual && !visitados[v] {

				visitados[v] = true
				caminho = append(caminho, v)

				buscar(v, custo+peso)

				visitados[v] = false
				caminho = caminho[:len(caminho)-1]
			}
		}
	}

	buscar(0, 0)

	if len(melhorCaminho) == 0 {
		fmt.Println("Não existe caminho passando por todos os vértices!")
		return
	}

	fmt.Println("Menor caminho passando por todos os vértices:")

	for i := 0; i < len(melhorCaminho); i++ {
		fmt.Print(vertices[melhorCaminho[i]])

		if i < len(melhorCaminho)-1 {
			fmt.Print(" -> ")
		}
	}

	fmt.Println("\nDistância total:", melhorCusto, "KM")
}