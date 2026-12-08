package main

import (
	"ALGORITMO_BELLMAN_FORD/algoritmo-sem-ciclo-negativo"
	"ALGORITMO_BELLMAN_FORD/algoritmo-com-ciclo-negativo"
	"ALGORITMO_BELLMAN_FORD/menor-caminho-por-todos-os-vertices"
	"fmt"
)

func main(){
	fmt.Print("\n")
	fmt.Println("====ALGORITMO SEM CICLO NEGATIVO====")
	sem_ciclo_negativo.Sem_ciclo_negativo()
	fmt.Println("====================================")
	fmt.Print("\n")
	fmt.Println("====ALGORITMO COM CICLO NEGATIVO====")
	com_ciclo_negativo.Com_ciclo_negativo()
	fmt.Println("====================================")
	fmt.Print("\n")
	fmt.Println("====ALGORITMO PASSANDO POR TODOS OS VÉRTICES (MENOR CAMINHO DENTRO DESSA CONDIÇÃO)====")
	menor_caminho_por_todos_os_vertices.Menor_caminho_por_todos_os_vertices()
	fmt.Println("======================================================================================")
	fmt.Print("\n")
}