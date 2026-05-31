package main

import (
	"fmt"
)

type Testcase struct {
	n int32
	k int32
	r_q int32
	c_q int32
	obstacles [][]int32
}

func main() {
	testcases := []Testcase{
		{
			n: 4,
			k: 0,
			r_q: 4,
			c_q: 4,
		},
		{
			n: 5,
			k: 3,
			r_q: 4,
			c_q: 3,
			obstacles: [][]int32{
				{5, 5},
				{4, 2},
				{2, 3},
			},
		},
	}


	for _, tc := range testcases {
		attackSquareCount := queensAttack(tc.n, tc.k, tc.r_q, tc.c_q, tc.obstacles)
		fmt.Printf("attack square count: %d\n", attackSquareCount)
	}
}

func queensAttack(n int32, k int32, r_q int32, c_q int32, obstacles [][]int32) int32 {
	attackSquareCount := int32(0) 
	obstaclesM := make(map[int32]map[int32]bool, 0)

	for _, obstacle := range obstacles {
		if _, ok := obstaclesM[obstacle[0]]; !ok {
			obstaclesM[obstacle[0]] = make(map[int32]bool, 0)
		}
		obstaclesM[obstacle[0]][obstacle[1]] = true
	}

	directionVecs := [][]int32{
		{1, 0},
		{1, 1},
		{0, 1},
		{-1, 1},
		{-1, 0},
		{-1, -1},
		{0, -1},
		{1, -1},
	}

	// traversal through the squares queen can attack 
	for _, dir := range directionVecs {
		cur_r_q := r_q
		cur_c_q := c_q

		for {
			cur_r_q += dir[0]
			cur_c_q += dir[1]

			if cur_r_q < 1 || cur_r_q > n {
				break
			}

			if cur_c_q < 1 || cur_c_q > n {
				break
			}

			if row, ok := obstaclesM[cur_r_q]; ok {
				if _, ok := row[cur_c_q]; ok {
					break // found an obstacle
				}
			}

			attackSquareCount++
		}
	}

	return attackSquareCount
}
