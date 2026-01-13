package main

import (
	"fmt"

	"golang.org/x/exp/constraints"
)

func main() {
	mass := []int{4, 3, 2, 5, 43}
	//mass2 := SortItemsLong(mass)
	mass3 := SortItemsFast(mass)
	//fmt.Println(mass2)
	fmt.Println(mass3)
}

// поиск в отсортированом массиве или слайсе
func BinaryAlgoritm(slice []int, item int) int {
	low := 0
	heigh := len(slice) - 1

	var mid, guess int

	for low <= heigh {
		mid = (low + heigh) / 2
		guess = slice[mid]
		if guess == item {
			return guess
		} else if guess > item {
			heigh = mid - 1
		} else {
			low = mid + 1
		}
	}
	return 0
}

// 4, 3, 2, 5, 43
// сортировка выбором p.s. долга сортировка
func SortItemsLong[T constraints.Ordered](slice []T) []T {

	workingCopy := make([]T, len(slice))
	copy(workingCopy, slice)

	// возвращает наименьший элемент
	findSmall := func(slice *[]T) (T, int, bool) {

		var little T
		var idxLittle int

		if len(*slice) == 0 {
			return little, idxLittle, false
		}

		little = (*slice)[0]

		for i, item := range (*slice)[1:] {
			if little > item {
				little = item
				idxLittle = i + 1
			}
		}
		return little, idxLittle, true
	}
	for i := 0; i < len(workingCopy)-1; i++ {
		littel, idxMin, ok := findSmall(&slice)
		slice = append(slice[:idxMin], slice[idxMin+1:]...)
		if ok {
			workingCopy[i] = littel
		}
	}
	return workingCopy
}

// по алгоритму властвуй и разделяй
// от большего к меньшому, но также можно легко передалть и по возрастанию, поменяв знаки.
func SortItemsFast[T constraints.Ordered](slice []T) []T {
	if len(slice) < 2 {
		return slice
	}
	sliceNew := make([]T, 0, len(slice)-1)
	var little = slice[0]
	for _, val := range slice {
		if little > val {
			little = val
		}
	}
	for _, val := range slice {
		if little != val {
			sliceNew = append(sliceNew, val)
		}
	}
	return append(SortItemsFast(sliceNew), little)
}
