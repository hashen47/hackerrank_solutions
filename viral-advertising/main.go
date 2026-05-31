package main

import (
	"fmt"
)

func pow(base, power int) int {
	v := 1
	for i := 0; i < power; i++ {
		v *= base 
	}
	return v
}

func main() {
	n := 3
	count := 5 * pow(3, n) / pow(2, n)
	fmt.Println(count)
}
