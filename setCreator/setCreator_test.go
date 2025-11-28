package main

import (
	"fmt"
	"math/rand"
	"testing"
)

func BenchmarkArreySet(b *testing.B) {
	// таблица значений
	size := []int{10, 100, 1000}
	for _, count := range size {
		name := fmt.Sprintf("Size set: %d", count)
		set := CreatRandomSet(count, CreatSet())
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				set.Add(rand.Intn(10000))
			}
		})
	}

}

func BenchmarkMapSet(b *testing.B) {
	size := []int{10, 100, 1000}
	for _, count := range size {
		name := fmt.Sprintf("Size set: %d", count)
		set := CreatRandomSet(count, CreatSetMap())
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				set.Add(rand.Intn(10000))
			}
		})
	}
}

var rnd = rand.New(rand.NewSource(42))

func CreatRandomSet[T interface {
	Add(number int)
}](size int, set T) T {
	for i := 0; i < size; i++ {
		n := rnd.Intn(100000)
		set.Add(n)
	}
	return set
}
