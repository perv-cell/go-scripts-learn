// package for learn and test tasks
package main

import "fmt"

//find perfect number
func main() {

	for i := 1; i < 1000; i++ {
		sum := 0
		for j := 1; j < i; j++ {
			if i%j == 0 {
				sum += j
			}
		}
		if sum == i {
			fmt.Println(i)
		}
	}
}
