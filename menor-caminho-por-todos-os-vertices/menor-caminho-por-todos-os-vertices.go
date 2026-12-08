package menor_caminho_por_todos_os_vertices

import "fmt"

func Menor_caminho_por_todos_os_vertices() {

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
		{1, 2, -3},
		{1, 6, 8},
		{4, 2, -7},
		{2, 5, 12},
		{2, 6, 4},
		{3, 1, 6},
		{4, 6, 10},
		{5, 3, 7},
		{5, 4, 6},
		{6, 7, 5},
		{6, 8, 1},
		{7, 1, 7},
		{7, 9, 5},
		{8, 9, -2},
		{7, 8, 2},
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