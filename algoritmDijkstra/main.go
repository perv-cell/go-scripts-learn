package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

func main() {
	// возможные пути с весами(расстоянием) до них
	// p.s. если данные будут записаны соответсвенно не верно будет ошибка

	start := "A"
	wightWay := []float64{10, 5, 4, 20, 15, 20, 3, 4}
	possibleWays := []string{"A-B", "A-C", "C-B", "B-D", "B-G", "C-G", "D-H", "G-H"}

	// необходимо добарться до точки H

	// граф будет состоять из мапы в которую вложена другая, так как нам нужно будет вписывать
	// точку, значение которой другая точка, а у другой точки значение расстаяние между первой и второй
	graph := make(map[string]map[string]float64)
	coasts := make(map[string]float64)
	parants := make(map[string]string)
	processed := make([]string, 1)

	// заполним таблицу graph и parants для того, чтобы потом анализировать стоимость пройденых путей
	// записываю первых соседий от начальной точки в стоимость,
	// стоимоть других точек не известна и будет равна бесконечности
	for i, way := range possibleWays {
		coast := wightWay[i]
		startPoint, endPoint, found := strings.Cut(way, "-")
		if !found {
			panic("путь должен быть записан ввиде названия двух точек и дефиса: A-B")
		}
		coasts[endPoint] = math.Inf(1) // проводим инициализацию что стоимости всех точек = бесконечности

		if _, exists := graph[startPoint]; !exists {
			graph[startPoint] = make(map[string]float64)
		}
		graph[startPoint][endPoint] = coast
	}
	// здесь мы обозначаем стоимость точек от начально, то есть самые первые узлы,которые нам известны
	for i, way := range possibleWays {
		coast := wightWay[i]
		startPoint, endPoint, found := strings.Cut(way, "-")
		if !found {
			panic("путь должен быть записан ввиде названия двух точек и дефиса: A-B")
		}
		if startPoint == start {
			coasts[endPoint] = coast
		}
	}

	var node string
	node = findLowestCostNode(coasts, &processed)
	for node != "" {
		cost := coasts[node]
		neighbors := graph[node]
		for n := range neighbors {
			newCost := cost + neighbors[n]
			if coasts[n] > newCost {
				coasts[n] = newCost
				parants[n] = node
			}
		}
		processed = append(processed, node)
		node = findLowestCostNode(coasts, &processed)
	}
	fmt.Println(parants)
	fmt.Println(coasts["H"])
}

func findLowestCostNode(costs map[string]float64, processed *[]string) string {
	lowest_coast := math.Inf(1)
	var lowest_coast_node = ""
	for node := range costs {
		cost := costs[node]
		if cost < lowest_coast && !slices.Contains(*processed, node) {
			lowest_coast_node = node
			lowest_coast = cost
		}
	}
	return lowest_coast_node
}
