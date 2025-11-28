package main

import "fmt"

func main() {
	sum := 0
	for i := 100; i <= 999; i++ {
		temp := i
		sumDigit := 0
		for temp != 0 {
			sumDigit += temp % 10
			temp /= 10
		}
		if sumDigit == 8 {
			sum++
		}
	}
	fmt.Println(sum)
}
