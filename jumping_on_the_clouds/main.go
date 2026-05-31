package main

import (
	"fmt"
)

func gcd(a, b int) int {
	prevB := 0 

	for {
		if b > a {
			temp := a
			a     = b
			b     = temp
		}

		if b == 0 {
			break
		}

		prevB = b
		b     = a % b
	}

	return prevB
}

func lcm(a, b int) int {
	return (a * b) / gcd(a, b)
}

type TestCase struct {
	a      int
	b      int
	expect int
}

func main() {
	testcases := []TestCase{
		{3, 4, 12},
		{5, 10, 10},
	}

	for _, tc := range testcases {
		result := lcm(tc.a, tc.b)
		if result != tc.expect {
			fmt.Printf("FAIL: a: %2d, b: %2d, expect: %2d, real: %2d\n", tc.a, tc.b, tc.expect, result)
		} else {
			fmt.Printf("SUCCESS: a: %2d, b: %2d, expect: %2d\n", tc.a, tc.b, tc.expect)
		}
	}
}
