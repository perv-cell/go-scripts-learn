package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {

	var startPoint, endPoint string
	fmt.Println("Напишите начальную точку")
	_, err := fmt.Scan(&startPoint)
	if err != nil {
		fmt.Errorf("Необходимо ввести одну латинскую букву")
	}
	fmt.Println("Напишите конечную точку")
	_, err = fmt.Scan(&endPoint)
	if err != nil {
		fmt.Errorf("Необходимо ввести одну латинскую букву")
	}

	fmt.Println("Введите все имеющиеся рёбра у графа в виде A-B как одно ребро\n последовательность букв влияет, пишите в соответвии с направлением")

	scanner := bufio.NewScanner(os.Stdin)

	// первым делом заполняется граф точки список из его соседей
	var lenForMassProcessed int
	var graph = make(map[string][]string)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		edge := scanner.Text()
		start, end, ok := strings.Cut(edge, "-")
		if ok {
			if _, ok := graph[start]; ok {
				graph[start] = append(graph[start], end)
			} else {
				mass := make([]string, 0, 1)
				mass = append(mass, end)
				graph[start] = mass
				lenForMassProcessed += 1
			}
		}
	}
	// далее мы реализуем очередь, то есть будем брать у точки соседей и проверять нет ли среди имеющихся конечной
	// если пути из одной точки будут расходится, то будем сохранять эти пути как 2 разных, для отслеживания наикротчайшего маршрута
	var lenWay int
	processedPoint := make([]string, 0, lenForMassProcessed)
	queuePoint := make([]string, 0, lenForMassProcessed)
	point := startPoint

search:
	for point != endPoint {
		lenWay += 1
		neighbours := graph[point]

		for _, neighbour := range neighbours {
			if ok := slices.Contains(processedPoint, neighbour); !ok {
				if neighbour == endPoint {
					lenWay += 1
					break search
				}
				queuePoint = append(queuePoint, neighbour)
			}
		}
		processedPoint = append(processedPoint, point)
		queuePoint = queuePoint[1:]
		point = queuePoint[0]
	}
	fmt.Println(lenWay)
}
