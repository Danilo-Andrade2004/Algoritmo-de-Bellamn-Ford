package com_ciclo_negativo

import "fmt"

func Com_ciclo_negativo() {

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
		{2, 6, 5},
		{3, 1, 6},
		{4, 6,10},
		{5, 3, 7},
		{5, 4, 6},
		{6, 7,-2},
		{6, 9,-2},
		{7, 1, 7},
		{7, 9,-3},
		{8, 6, 1},
		{9, 6, 1},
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
				
        	cicloNegativo = true
        	predecessores[v] = u
        	atual := v
				
        	for i := 0; i < len(vertices); i++ {
            	atual = predecessores[atual]
        	}
				
        	ciclo := []int{}
        	inicio := atual
        	ciclo = append(ciclo, inicio)
        	atual = predecessores[inicio]
				
        	for atual != inicio {
            	ciclo = append(ciclo, atual)
            	atual = predecessores[atual]
        	}
				
        	ciclo = append(ciclo, inicio)
				
        	fmt.Println("Ciclo negativo encontrado:")
				
        	for i := len(ciclo) - 1; i >= 0; i-- {
            	fmt.Print(vertices[ciclo[i]])
					
            	if i > 0 {
            		fmt.Print(" -> ")
            	}
        	}
				
        	fmt.Println()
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