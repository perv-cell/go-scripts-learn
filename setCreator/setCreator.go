// используйте пакет для проверки скорости реализации Set
// проверку той или иной функции можно осуществить с помощью go test bench=.
package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	rand.Seed(time.Now().UnixNano())

	setArrey := CreatSet()
	setMap := CreatSetMap()
	var number int
	for i := 0; i < 10000; i++ {
		number = rand.Intn(1000)
		setArrey.Add(number)
		setMap.Add(number)
	}
	fmt.Println(setArrey.Show(), setMap.Show(), len(setArrey.intSet), len(setMap.set))
}

// реализация множества с помошью массива
type IntSetArrey struct {
	intSet []int
}

func CreatSet() *IntSetArrey {
	set := []int{}
	return &IntSetArrey{intSet: set}
}

func (i *IntSetArrey) Contains(number int) bool {
	for _, num := range i.intSet {
		if num == number {
			return false
		}
	}
	return true
}

func (i *IntSetArrey) Show() []int {
	return i.intSet
}

func (i *IntSetArrey) Add(number int) {
	if i.Contains(number) {
		i.intSet = append(i.intSet, number)
	}
}

// реализация set с помошью map
type IntSetMap struct {
	set map[int]int
}

func (i *IntSetMap) Add(number int) {
	if _, exists := i.set[number]; !exists {
		i.set[number] = 1
	}
}

func (i *IntSetMap) Show() []int {
	intSet := []int{}
	for key, _ := range i.set {
		intSet = append(intSet, key)
	}
	return intSet
}
func CreatSetMap() *IntSetMap {
	set := make(map[int]int)
	return &IntSetMap{set: set}
}
