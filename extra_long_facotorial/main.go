package main

import (
	"fmt"
	"math/big"
)

func extraLongFactorial(n int) {
	val := &big.Int{}
	val.SetInt64(int64(1))
	for i := 2; i <= n; i++ {
		temp := &big.Int{}
		temp.SetInt64(int64(0))
		for j := 0; j < i; j++ {
			temp.Add(temp, val)
		}
		val.Set(temp)
	}

	fmt.Printf("factorial (%3d): %s\n", n, val)
}

func main() {
	for i := 1; i < 10; i++ {
		extraLongFactorial(i)
	}
}
