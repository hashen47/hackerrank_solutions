package main

import (
	"fmt"
)

type Testcase struct {
	data []int32
	k    int32
}

func main() {
	testcases := []Testcase{
		{
			data: []int32{1, 7, 2, 4},
			k:3,
		},
		{
			data: []int32{19, 10, 12, 10, 24, 25, 22},
			k:4,
		},
		{
			data: []int32{278, 576, 496, 727, 410, 124, 338, 149, 209, 702, 282, 718, 771, 575, 436},
			k:7,
		},
	}

	for _, tc := range testcases {
		fmt.Printf("(nonDivisibleSubsetExponential) max length: %d\n", nonDivisibleSubsetExponential(tc.k, tc.data))
		fmt.Printf("(nonDivisibleSubsetLinear) max length: %d\n", nonDivisibleSubsetLinear(tc.k, tc.data))
	}
}

func _nonDivisibleSubset(cur int, k int32, s *[]int32, arr *[1<<17]int32, arrI int) int32 {
	if cur >= len(*s) {
		return int32(0)
	}

	for j := 0; j < arrI; j++ {
		if ((*s)[cur] + (*arr)[j]) % k == 0 {
			return int32(0)
		}
	}

	maxLen := int32(0)
	(*arr)[arrI] = (*s)[cur]
	for i := cur+1; i <= len(*s); i++ {
		length := 1 + _nonDivisibleSubset(i, k, s, arr, arrI+1)
		if length > maxLen {
			maxLen = length
		}
	}

	return maxLen
}

func nonDivisibleSubsetExponential(k int32, s []int32) int32 {
	maxLen := int32(0)
	arrI := 0
	arr := [1<<17]int32{}
	for i := 0; i < len(s); i++ {
		if maxLen >= int32(len(s)) -int32(i) -1 {
			break
		}
		length := _nonDivisibleSubset(i, k, &s, &arr, arrI)
		if length > maxLen {
			maxLen = length
		}
	}
	return maxLen
}

func nonDivisibleSubsetLinear(k int32, s []int32) int32 {
	maxLen := int32(0)
	remM := make(map[int32]int32, 0) // remainder frequencies 

	for i := int32(0); i <= k; i++ {
		remM[i] = 0
	}

	for _, n := range s {
		rem := n % k
		remM[rem]++
	}

	if count, _ := remM[0]; count > 0 {
		maxLen++
	}

	for i := int32(1); i <= k/2; i++ {
		if i == k - i {
			count, _ := remM[i]
			if count > 1 {
				maxLen++
			}
			continue
		}

		count1, _ := remM[i]
		count2, _ := remM[k-i]

		if count1 > count2 {
			maxLen += count1
		} else {
			maxLen += count2
		}
	}

	return maxLen
}
