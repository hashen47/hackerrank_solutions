package main

import (
	"fmt"
)

func reverse(n int) int {
	r    := 0
	temp := n
	for {
		if temp == 0 {
			break
		}
		r *= 10
		r += temp%10
		temp /= 10
	}
	return r
}

func main() {
	for i := 1; i < 100; i++ {
		fmt.Printf("number: %d, reverse: %d\n", i, reverse())
	}
}
